package coverage

import (
	"atd-tools/config"
	"atd-tools/pkg/atom"
	"atd-tools/pkg/exploration"
	"atd-tools/pkg/ollama"
	"atd-tools/pkg/pipeline"
	"atd-tools/pkg/prompt"

	"encoding/json"
	"fmt"
	"os"

	"path/filepath"
	"sort"
	"strings"
)

type CheckAtomRow struct {
	AtomID     string `json:"atom_id"`
	ImplLinks  int    `json:"impl_links"`
	TestLinks  int    `json:"test_links"`
	Semantic   string `json:"semantic"`
	Resolution string `json:"resolution,omitempty"`
	Status     string `json:"status"`
	// SupersededBy names the replacement of a DEPRECATED atom, when known.
	SupersededBy string `json:"superseded_by,omitempty"`
	// Via says, in a change scope, what brought the atom in: the atom file
	// itself, or the changed declarations that link it.
	Via []string `json:"via,omitempty"`
}

type CheckSummary struct {
	Total        int `json:"total"`
	WithImpl     int `json:"with_impl"`
	WithTests    int `json:"with_tests"`
	NotLinkable  int `json:"not_linkable"`
	SemanticPass int `json:"semantic_pass"`
	SemanticFail int `json:"semantic_fail"`
}

type CheckReport struct {
	Mode    string         `json:"mode"`
	Rows    []CheckAtomRow `json:"rows"`
	Summary CheckSummary   `json:"summary"`
}

type CoverageReport struct {
	Text string
}

// Exit statuses of a check.
const (
	ExitOK       = 0
	ExitFindings = 2 // a link problem introduced by the change, or --strict found a gap
	ExitEmpty    = 3 // nothing was in scope, so nothing was checked
)

// Options selects what a check looks at and how strict it is.
type Options struct {
	AtomID   string
	File     string
	DocsDir  string
	Full     bool
	Semantic bool
	// Since names the base of a change scope. With no mode set at all the
	// scope is the changes since HEAD.
	Since string
	// Staged restricts the scope to what is staged for the next commit.
	Staged bool
	// GitArgs is the older way to name a scope: arguments for git diff.
	GitArgs []string
	// Strict makes the check fail when an atom in scope lacks an
	// implementation or tests.
	Strict bool
	// WholeFiles brings in every atom linked from a changed file, not only
	// those whose declaration the change touched.
	WholeFiles bool
	// Untagged lists the changed declarations that no tag covers.
	Untagged bool
}

// Result is a finished check.
type Result struct {
	Text   string
	Exit   int
	Report *CheckReport
}

// GenerateReport is the entry point older callers use; it runs a check
// with default strictness and returns its text.
func GenerateReport(mode, atomID, filePath, docsDir string, full, semantic bool, gitArgs []string) (*CoverageReport, error) {
	res, err := Run(Options{AtomID: atomID, File: filePath, DocsDir: docsDir, Full: full, Semantic: semantic, GitArgs: gitArgs})
	if err != nil {
		return nil, err
	}
	return &CoverageReport{Text: res.Text}, nil
}

// Run performs a check.
//
// @spec-link [[service_atd_check]]
func Run(o Options) (*Result, error) {
	docsDir := o.DocsDir
	if docsDir == "" {
		docsDir = config.DocsDir()
	}

	explorer := exploration.NewExplorer(config.ProjectRoot(), docsDir)
	if err := explorer.Load(false); err != nil {
		return nil, fmt.Errorf("failed to load ATD graph: %v", err)
	}

	var atomIDs []string
	var mode, header string
	var change *changeScope

	switch {
	case o.Full:
		mode = "full"
		absDocsDir := docsDir
		if !filepath.IsAbs(absDocsDir) {
			absDocsDir = filepath.Join(explorer.ProjectRoot, absDocsDir)
		}
		for id, node := range explorer.Graph.Atoms {
			if node != nil && node.FilePath != "" && !underDir(node.FilePath, absDocsDir) {
				// Skip atoms whose file lives outside the configured docs
				// path (e.g. nested test fixtures such as tests/trace/docs/
				// or test-workspace/ under the project root) -- full mode
				// must report on the configured docs corpus, not everything
				// ListFiles happened to walk under the project root.
				continue
			}
			atomIDs = append(atomIDs, id)
		}
		sort.Strings(atomIDs)

	case o.AtomID != "":
		mode = "atom"
		canonicalID, resolveErr := explorer.CanonicalAtomID(o.AtomID)
		if resolveErr != nil {
			if suggestion := explorer.SuggestAtomID(o.AtomID); suggestion != "" {
				return nil, fmt.Errorf("atom '%s' not found in workspace (did you mean '%s'?)", o.AtomID, suggestion)
			}
			return nil, fmt.Errorf("atom '%s' not found in workspace", o.AtomID)
		}
		atomIDs = []string{canonicalID}

	case o.File != "":
		mode = "file"
		rel, err := ProjectRel(explorer.ProjectRoot, o.File)
		if err != nil {
			return nil, err
		}
		if _, err := os.Stat(filepath.Join(explorer.ProjectRoot, rel)); err != nil {
			return nil, fmt.Errorf("%s: no such file in the project", rel)
		}
		seen := make(map[string]bool)
		nTags := 0
		for _, sl := range explorer.SpecLinks {
			if sl.FilePath == rel {
				nTags++
				if !seen[sl.AtomID] {
					atomIDs = append(atomIDs, sl.AtomID)
					seen[sl.AtomID] = true
				}
			}
		}
		for _, tl := range explorer.TestLinks {
			if tl.TestFile == rel {
				nTags++
				if !seen[tl.AtomID] {
					atomIDs = append(atomIDs, tl.AtomID)
					seen[tl.AtomID] = true
				}
			}
		}
		header = fmt.Sprintf("Scope: file %s: %d tags, %d atoms\n", rel, nTags, len(atomIDs))

	default:
		mode = "diff"
		var scope *Scope
		var err error
		switch {
		case o.Staged:
			scope, err = StagedScope(explorer.ProjectRoot)
		case len(o.GitArgs) > 0:
			scope, err = DiffArgsScope(explorer.ProjectRoot, o.GitArgs)
		default:
			base := o.Since
			if base == "" {
				base = "HEAD"
			}
			scope, err = SinceScope(explorer.ProjectRoot, base)
		}
		if err != nil {
			return nil, err
		}
		change = resolveScope(explorer, scope, o.WholeFiles)
		atomIDs = change.atomIDs
		header = change.header()
	}

	title := fmt.Sprintf("# ATD Coverage Report (mode: %s)\n", mode)
	if len(atomIDs) == 0 {
		text := title + header + "\n" + emptyMessage(mode, o, change)
		exit := ExitEmpty
		if change != nil {
			text += change.footer(o)
			if len(change.newProblems) > 0 {
				exit = ExitFindings
			}
		}
		return &Result{Text: text, Exit: exit}, nil
	}

	report, err := buildCoverageReport(mode, atomIDs, explorer, o.Semantic)
	if err != nil {
		return nil, err
	}
	if change != nil {
		for i := range report.Rows {
			report.Rows[i].Via = change.via[report.Rows[i].AtomID]
		}
	}

	res := &Result{Report: report}
	text := title + header + "\n" + formatCheckBody(report)
	if change != nil {
		text += change.footer(o)
		if len(change.newProblems) > 0 {
			res.Exit = ExitFindings
		}
	}
	// Coverage gaps fail the check only when the caller asked for it.
	// @spec-link [[rule_atd_check_strict_is_opt_in]]
	if o.Strict {
		var gaps []string
		for _, row := range report.Rows {
			if row.Status == "NO_IMPL" || row.Status == "NO_TESTS" || row.Status == "SEMANTIC_FAIL" {
				gaps = append(gaps, fmt.Sprintf("%s (%s)", row.AtomID, row.Status))
			}
		}
		if len(gaps) > 0 {
			text += fmt.Sprintf("\nFAIL (--strict): %d atoms in scope lack an implementation or tests: %s\n", len(gaps), strings.Join(gaps, ", "))
			res.Exit = ExitFindings
		} else {
			text += "\nPASS (--strict): every atom in scope has an implementation and tests.\n"
		}
	}
	res.Text = text
	return res, nil
}

// emptyMessage says, in a way that cannot be read as a pass, that nothing
// was checked and what to run instead.
// @spec-link [[rule_atd_check_empty_scope_is_not_a_pass]]
func emptyMessage(mode string, o Options, change *changeScope) string {
	switch mode {
	case "file":
		return "NOTHING CHECKED: no tag in this file names an atom.\n"
	case "full":
		return "NOTHING CHECKED: the project has no atoms.\n"
	}
	if change != nil && len(change.scope.Files) > 0 {
		return "NOTHING CHECKED: none of the changed files is an atom or carries a tag that names one.\n"
	}
	msg := "NOTHING CHECKED: no file is in this scope.\n"
	if !o.Staged && len(o.GitArgs) == 0 && (o.Since == "" || o.Since == "HEAD") {
		msg += "The working tree has no change since HEAD. To check work that is already committed, name the commit it started from:\n" +
			"  atd check --since <base>     e.g. --since HEAD~1, --since main, --since <sha of the last sync>\n"
	}
	return msg
}

func buildCoverageReport(mode string, atomIDs []string, explorer *exploration.Explorer, semantic bool) (*CheckReport, error) {
	report := &CheckReport{Mode: mode}

	implByAtom := make(map[string][]exploration.SpecLink)
	for _, sl := range explorer.SpecLinks {
		implByAtom[sl.AtomID] = append(implByAtom[sl.AtomID], sl)
	}
	testByAtom := make(map[string][]exploration.TestLink)
	for _, tl := range explorer.TestLinks {
		testByAtom[tl.AtomID] = append(testByAtom[tl.AtomID], tl)
	}

	for _, id := range atomIDs {
		implLinks := implByAtom[id]
		testLinks := testByAtom[id]

		row := CheckAtomRow{
			AtomID:    id,
			ImplLinks: len(implLinks),
			TestLinks: len(testLinks),
			Semantic:  "-",
		}

		node := explorer.Graph.Atoms[id]
		switch {
		case node != nil && !atom.IsCodeLinkable(node.Type):
			// @spec-link [[rule_atd_business_atoms_not_code_linked]]
			row.Status = "N/A"
		case row.ImplLinks == 0:
			row.Status = "NO_IMPL"
		case row.TestLinks == 0:
			row.Status = "NO_TESTS"
		default:
			row.Status = "OK"
		}
		// @spec-link [[specification_atd_atom_retirement]]
		if node, ok := explorer.Graph.Atoms[id]; ok && atom.IsDeprecated(node.Status) {
			row.Status = "DEPRECATED"
			row.SupersededBy = node.SupersededBy
		}

		if semantic && len(implLinks) > 0 {
			atomData, err := explorer.ResolveAtom(id)
			if err == nil {
				persona := prompt.PersonaTechLead
				if atomData.Layer == "BUSINESS" {
					persona = prompt.PersonaPM
				}

				curated := prompt.CuratedAuditAtom{
					ID:          atomData.ID,
					Type:        atomData.Type,
					Layer:       atomData.Layer,
					Intent:      atomData.Intent,
					Logic:       atomData.Logic,
					Expectation: atomData.Expectation,
				}

				sl := implLinks[0]
				snippet, _ := getSnippet(sl.FilePath, sl.Line, 30)
				auditPrompt := prompt.AuditCodeBuild(persona, curated, snippet)
				resp, queryErr := ollama.Query("code_analysis", auditPrompt, prompt.AuditCodeFormat())

				if queryErr == nil && resp != nil {
					fmt.Fprintf(os.Stderr, "[DEBUG] LLM Response: %s\n", resp.Response)
				}

				if queryErr == ollama.ErrIDEFallback {
					row.Semantic = "PENDING"
					pipeline.WritePromptFile("check_semantic_"+id, auditPrompt)
					pipeline.WriteTaskList("check --semantic --atom "+id, []pipeline.PendingTask{
						{
							PromptFile:   "check_semantic_" + id + ".prompt",
							ResultFile:   "check_semantic_" + id + ".result",
							Instruction:  "validate if code implements atom",
							OutputSchema: `{"passed": bool, "resolutionMessage": "string"}`,
						},
					})
				} else if queryErr == nil {
					var rawResult map[string]interface{}
					if json.Unmarshal([]byte(resp.Response), &rawResult) == nil {
						if msg, ok := rawResult["resolutionMessage"].(string); ok {
							row.Resolution = msg
						} else if msg, ok := rawResult["resolution_message"].(string); ok {
							row.Resolution = msg
						} else if msg, ok := rawResult["message"].(string); ok {
							row.Resolution = msg
						}

						passed := false
						if p, ok := rawResult["passed"].(bool); ok {
							passed = p
						}

						if passed {
							row.Semantic = "PASS"
						} else {
							row.Semantic = "FAIL"
							row.Status = "SEMANTIC_FAIL"
						}
					}
				}
			}
		}

		report.Rows = append(report.Rows, row)
		report.Summary.Total++
		if row.Status == "N/A" {
			report.Summary.NotLinkable++
		}
		if row.ImplLinks > 0 {
			report.Summary.WithImpl++
		}
		if row.TestLinks > 0 {
			report.Summary.WithTests++
		}
		if row.Semantic == "PASS" {
			report.Summary.SemanticPass++
		}
		if row.Semantic == "FAIL" {
			report.Summary.SemanticFail++
		}
	}

	return report, nil
}

// underDir reports whether path lives at or below dir.
func underDir(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	if err != nil {
		return false
	}
	return rel == "." || (!strings.HasPrefix(rel, "..") && !filepath.IsAbs(rel))
}

func getSnippet(filePath string, line, context int) (string, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}

	lines := strings.Split(string(content), "\n")
	start := line - context
	if start < 0 {
		start = 0
	}
	end := line + context
	if end > len(lines) {
		end = len(lines)
	}

	return strings.Join(lines[start:end], "\n"), nil
}

func formatCheckReport(r *CheckReport) string {
	return fmt.Sprintf("# ATD Coverage Report (mode: %s)\n\n", r.Mode) + formatCheckBody(r)
}

// formatCheckBody renders the table, the summary and the warnings.
func formatCheckBody(r *CheckReport) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("%-50s %6s %6s %9s %14s\n", "Atom ID", "Impl", "Tests", "Semantic", "Status"))
	sep := strings.Repeat("-", 90) + "\n"
	sb.WriteString(sep)

	for _, row := range r.Rows {
		sb.WriteString(fmt.Sprintf("%-50s %6d %6d %9s %14s\n",
			row.AtomID, row.ImplLinks, row.TestLinks, row.Semantic, row.Status))
	}

	sb.WriteString(sep)
	sb.WriteString(fmt.Sprintf("\nSummary: %d atoms | %d with impl | %d with tests",
		r.Summary.Total, r.Summary.WithImpl, r.Summary.WithTests))
	if r.Summary.SemanticPass+r.Summary.SemanticFail > 0 {
		sb.WriteString(fmt.Sprintf(" | semantic: %d pass / %d fail",
			r.Summary.SemanticPass, r.Summary.SemanticFail))
	}
	sb.WriteString("\n")
	if r.Summary.NotLinkable > 0 {
		sb.WriteString(fmt.Sprintf("N/A: %d REQUIREMENT / USER_STORY / VISION / CONTRACT atoms, which code never links (end-to-end tests may).\n", r.Summary.NotLinkable))
	}

	hasDeprecated := false
	for _, row := range r.Rows {
		if row.Status != "DEPRECATED" || row.ImplLinks+row.TestLinks == 0 {
			continue
		}
		if !hasDeprecated {
			sb.WriteString("\n--- WARNING: links to DEPRECATED atoms ---\n")
			hasDeprecated = true
		}
		replacement := "no replacement named"
		if row.SupersededBy != "" {
			replacement = "superseded by [[" + row.SupersededBy + "]]"
		}
		sb.WriteString(fmt.Sprintf("[%s]: %d @spec-link, %d @test-link still point here; %s\n", row.AtomID, row.ImplLinks, row.TestLinks, replacement))
	}

	hasFailures := false
	for _, row := range r.Rows {
		if row.Semantic == "FAIL" && row.Resolution != "" {
			if !hasFailures {
				sb.WriteString("\n--- Semantic Failure Details ---\n")
				hasFailures = true
			}
			sb.WriteString(fmt.Sprintf("[%s]: %s\n", row.AtomID, row.Resolution))
		}
	}

	return sb.String()
}