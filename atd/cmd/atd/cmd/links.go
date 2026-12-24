package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"atd-tools/config"
	"atd-tools/pkg/atom"
	"atd-tools/pkg/coverage"
	"atd-tools/pkg/exploration"
	"atd-tools/pkg/links"
	"atd-tools/pkg/workspace"

	"github.com/spf13/cobra"
)

// @spec-link [[service_atd_links]]
var linksCmd = &cobra.Command{
	Use:   "links [file|dir ...]",
	Short: "Show which declaration each @spec-link / @test-link tag belongs to",
	Long: `links reads the tags in the code and says what each one is attached to.

A tag belongs to the declaration it sits directly above (no blank line),
the declaration whose body it is in, or the declaration it trails. In a file
without declarations (YAML, a Dockerfile) it belongs to the line or block
below it. A tag at the top of a file, or cut off from the code by a blank
line, is FILE-WIDE: it says "somewhere in here" and is reported as a problem.

  atd links                      summary of the project's tags and problems
  atd links <file> [...]         the declarations of a file and their tags
  atd links --atom <id>          every place an atom is linked from
  atd links --staged             the wrong or misplaced tags that the staged
                                 changes add (the pre-commit hook runs this)
  atd links --problems           every tag that is wrong or misplaced:
                                   unknown-atom       names an atom that does not exist
                                   file-wide          attached to no declaration
                                   type-not-linkable  REQUIREMENT / USER_STORY / VISION /
                                                      CONTRACT linked outside end-to-end tests
                                   placement-unknown  the file could not be read reliably
  atd links add <id> <file>:<name|line> [--test]
                                 write a tag on a declaration
  atd links move [file|dir ...]  propose (or with --write, apply) moving
                                 file-wide tags onto declarations

Offline and deterministic: no model is involved. With --problems the exit
status is 2 when at least one problem is listed.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		atomID, _ := cmd.Flags().GetString("atom")
		problems, _ := cmd.Flags().GetBool("problems")
		asJSON, _ := cmd.Flags().GetBool("json")
		untagged, _ := cmd.Flags().GetBool("untagged")

		explorer := exploration.NewExplorer(config.ProjectRoot(), config.DocsDir())
		if err := explorer.Load(false); err != nil {
			return fmt.Errorf("failed to load ATD graph: %v", err)
		}
		paths, err := projectPaths(explorer.ProjectRoot, args)
		if err != nil {
			return err
		}

		staged, _ := cmd.Flags().GetBool("staged")
		switch {
		case staged:
			return stagedLinkProblems(explorer)
		case problems:
			list := filterProblems(explorer.LinkProblems(), paths)
			if asJSON {
				if err := printJSON(list); err != nil {
					return err
				}
			} else {
				fmt.Print(formatProblems(list, 0))
			}
			if len(list) > 0 {
				return &ExitError{Code: 2}
			}
			return nil
		case atomID != "":
			return printAtomLinks(explorer, atomID, asJSON)
		case len(paths) > 0:
			return printFileLinks(explorer, paths, untagged, asJSON)
		}
		fmt.Print(linksSummary(explorer))
		return nil
	},
}

// stagedLinkProblems is the pre-commit gate: it fails when a line staged
// for commit adds a tag that names no atom, is attached to no declaration,
// or links an atom type that code never links. Tags that were already in
// the file are not its business. It reads the files as they are on disk.
//
// @spec-link [[rule_atd_new_link_problems_fail]]
func stagedLinkProblems(e *exploration.Explorer) error {
	scope, err := coverage.StagedScope(e.ProjectRoot)
	if err != nil {
		return err
	}
	files := map[string]coverage.ChangedFile{}
	for _, f := range scope.Files {
		files[f.Path] = f
	}
	var added []exploration.LinkProblem
	for _, p := range e.LinkProblems() {
		f, ok := files[p.Tag.File]
		if ok && scope.AddsProblem(e, f, p) {
			added = append(added, p)
		}
	}
	if len(added) == 0 {
		return nil
	}
	fmt.Printf("%d link tags added by this commit are wrong or misplaced:\n", len(added))
	fmt.Print(formatProblems(added, 0))
	fmt.Println("A tag goes directly above the declaration it is about (`atd links <file>` lists the declarations;")
	fmt.Println("`atd links add <id> <file>:<declaration>` writes one), and names an atom that exists.")
	return &ExitError{Code: 2}
}

func printJSON(v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(b))
	return nil
}

// projectPaths turns paths given on the command line into project-relative
// slash paths.
func projectPaths(root string, args []string) ([]string, error) {
	var out []string
	for _, a := range args {
		rel, err := projectRel(root, a)
		if err != nil {
			return nil, err
		}
		out = append(out, rel)
	}
	return out, nil
}

func projectRel(root, p string) (string, error) { return coverage.ProjectRel(root, p) }

func underAny(file string, paths []string) bool {
	if len(paths) == 0 {
		return true
	}
	for _, p := range paths {
		if p == "." || file == p || strings.HasPrefix(file, strings.TrimSuffix(p, "/")+"/") {
			return true
		}
	}
	return false
}

func filterProblems(list []exploration.LinkProblem, paths []string) []exploration.LinkProblem {
	var out []exploration.LinkProblem
	for _, p := range list {
		if underAny(p.Tag.File, paths) {
			out = append(out, p)
		}
	}
	return out
}

// formatProblems renders problems grouped by code. max caps the lines
// shown per code (0: no cap).
func formatProblems(list []exploration.LinkProblem, max int) string {
	if len(list) == 0 {
		return "No link problems.\n"
	}
	by := map[string][]exploration.LinkProblem{}
	for _, p := range list {
		by[p.Code] = append(by[p.Code], p)
	}
	var sb strings.Builder
	for _, code := range []string{exploration.ProblemUnknownAtom, exploration.ProblemTypeNotCode, exploration.ProblemUnsure, exploration.ProblemFileWide} {
		ps := by[code]
		if len(ps) == 0 {
			continue
		}
		sb.WriteString(fmt.Sprintf("%s (%d)\n", code, len(ps)))
		for i, p := range ps {
			if max > 0 && i == max {
				sb.WriteString(fmt.Sprintf("  ... %d more: atd links --problems\n", len(ps)-max))
				break
			}
			sb.WriteString("  " + p.String() + "\n")
		}
	}
	return sb.String()
}

func linksSummary(e *exploration.Explorer) string {
	scope := map[string]int{}
	total := 0
	for _, fs := range e.Scans {
		for _, t := range fs.Tags {
			scope[t.Scope]++
			total++
		}
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("%d tags in %d files\n", total, len(e.Scans)))
	for _, s := range []struct{ key, label string }{
		{links.ScopeDecl, "on a declaration"},
		{links.ScopeBlock, "on a block or statement"},
		{links.ScopeLine, "on a line"},
		{links.ScopeFile, "FILE-WIDE (attached to nothing)"},
		{links.ScopeUnknown, "in a file that could not be read"},
	} {
		if scope[s.key] > 0 {
			sb.WriteString(fmt.Sprintf("  %6d %s\n", scope[s.key], s.label))
		}
	}
	unchecked := uncheckedTags(e)
	for _, why := range slices.Sorted(maps.Keys(unchecked)) {
		sb.WriteString(fmt.Sprintf("  %6d naming an atom of another project (project:id): not checked, %s\n", unchecked[why], why))
	}
	problems := e.LinkProblems()
	if len(problems) == 0 {
		sb.WriteString("No link problems.\n")
		return sb.String()
	}
	count := map[string]int{}
	for _, p := range problems {
		count[p.Code]++
	}
	sb.WriteString("Problems (atd links --problems lists them):\n")
	for _, code := range []string{exploration.ProblemUnknownAtom, exploration.ProblemTypeNotCode, exploration.ProblemUnsure, exploration.ProblemFileWide} {
		if count[code] > 0 {
			sb.WriteString(fmt.Sprintf("  %6d %s\n", count[code], code))
		}
	}
	return sb.String()
}

// uncheckedTags counts the tags that were not checked, by reason.
func uncheckedTags(e *exploration.Explorer) map[string]int {
	counts := map[string]int{}
	for _, t := range e.Unchecked {
		counts[t.Why]++
	}
	return counts
}

func printAtomLinks(e *exploration.Explorer, atomID string, asJSON bool) error {
	id, err := e.CanonicalAtomID(atomID)
	if err != nil {
		return err
	}
	var tags []links.Tag
	for _, sl := range e.SpecLinksForAtom(id) {
		tags = append(tags, sl.Tag)
	}
	for _, tl := range e.TestLinksForAtom(id) {
		tags = append(tags, tl.Tag)
	}
	if asJSON {
		return printJSON(tags)
	}
	if len(tags) == 0 {
		fmt.Printf("[[%s]] is not linked from any file.\n", id)
		return nil
	}
	fmt.Printf("[[%s]]: %d tags\n", id, len(tags))
	for _, t := range tags {
		fmt.Printf("  %s  %s:%d  %s\n", t.Kind, t.File, t.Line, describeAnchor(t))
	}
	return nil
}

func describeAnchor(t links.Tag) string {
	if t.Scope == links.ScopeDecl || t.Scope == links.ScopeBlock {
		return fmt.Sprintf("%s (lines %d-%d)", t.Where(), t.Start, t.End)
	}
	if t.Note != "" {
		return t.Where() + ": " + t.Note
	}
	return t.Where()
}

// printFileLinks lists, for each file, its declarations with the tags on
// them, then the tags attached to nothing.
func printFileLinks(e *exploration.Explorer, paths []string, untaggedOnly, asJSON bool) error {
	var files []string
	for _, p := range paths {
		abs := filepath.Join(e.ProjectRoot, p)
		info, err := os.Stat(abs)
		if err != nil {
			return fmt.Errorf("%s: no such file in the project", p)
		}
		if !info.IsDir() {
			files = append(files, p)
			continue
		}
		for f := range e.Scans {
			if underAny(f, []string{p}) {
				files = append(files, f)
			}
		}
	}
	sort.Strings(files)
	var scans []*links.FileScan
	for _, f := range files {
		fs, err := e.ScanOne(f)
		if err != nil {
			return err
		}
		scans = append(scans, fs)
	}
	if asJSON {
		return printJSON(scans)
	}
	unresolved := map[string]bool{}
	for _, t := range e.Unresolved {
		unresolved[fmt.Sprintf("%s:%d:%s", t.File, t.Line, t.ID)] = true
	}
	for _, fs := range scans {
		kind := fs.Lang
		if fs.IsE2E {
			kind += ", end-to-end test"
		} else if fs.IsTest {
			kind += ", test"
		}
		fmt.Printf("%s (%s)\n", fs.File, kind)
		if fs.Unsure != "" {
			fmt.Printf("  !! could not read this file's declarations: %s\n", fs.Unsure)
		}
		tagText := func(t links.Tag) string {
			s := fmt.Sprintf("@%s-link [[%s]]", t.Kind, t.ID)
			if unresolved[fmt.Sprintf("%s:%d:%s", t.File, t.Line, t.ID)] {
				s += " (UNKNOWN ATOM)"
			}
			return s
		}
		for i, d := range fs.Decls {
			if d.Skip || d.Kind == "sfc-block" && !hasTagOn(fs, i) {
				continue
			}
			var on []string
			for _, t := range fs.Tags {
				if t.Decl == i {
					on = append(on, tagText(t))
				}
			}
			if !d.Named && len(on) == 0 {
				continue
			}
			if untaggedOnly && (len(on) > 0 || coveredByParent(fs, i)) {
				continue
			}
			tags := "-"
			if len(on) > 0 {
				tags = strings.Join(on, "  ")
			}
			fmt.Printf("  %5d-%-5d %-44s %s\n", d.Start, d.End, declLabel(fs, i), tags)
		}
		for _, t := range fs.Tags {
			if t.Decl >= 0 || untaggedOnly {
				continue
			}
			switch t.Scope {
			case links.ScopeBlock, links.ScopeLine:
				fmt.Printf("  %5d-%-5d %-44s %s\n", t.Start, t.End, t.Where(), tagText(t))
			default:
				fmt.Printf("  %5d       %-44s %s  <- %s\n", t.Line, t.Where(), tagText(t), t.Note)
			}
		}
	}
	return nil
}

func hasTagOn(fs *links.FileScan, i int) bool {
	for _, t := range fs.Tags {
		if t.Decl == i {
			return true
		}
	}
	return false
}

// coveredByParent reports whether a declaration sits inside a tagged one.
func coveredByParent(fs *links.FileScan, i int) bool {
	for p := fs.Decls[i].Parent; p >= 0; p = fs.Decls[p].Parent {
		if hasTagOn(fs, p) {
			return true
		}
	}
	return false
}

func declLabel(fs *links.FileScan, i int) string {
	d := fs.Decls[i]
	depth := 0
	for p := d.Parent; p >= 0; p = fs.Decls[p].Parent {
		if fs.Decls[p].Kind != "sfc-block" {
			depth++
		}
	}
	name := d.Name
	if !d.Named {
		name = "block: " + name
	}
	return strings.Repeat("  ", depth) + name
}

var linksAddCmd = &cobra.Command{
	Use:   "add <atom-id> <file>[:<declaration|line>]",
	Short: "Write a @spec-link (or --test: @test-link) tag on a declaration",
	Long: `add writes one tag directly above a declaration, in the file's own comment
syntax, and reads it back to confirm where it landed.

  atd links add rule_renewal_outlook internal/customers/contract.go:Outlook
  atd links add api_session internal/session/session.go:"type Session"
  atd links add rule_x web/tests/e2e/map.spec.ts:42 --test
  atd links add specification_game_image Dockerfile:12

The target is a declaration name as "atd links <file>" prints it (the short
form works too: Recall for (*Segment).Recall) or a line number, which means
the declaration at or around that line. In a file without declarations the
tag goes above the given line. With no target the file must have exactly one
declaration.

It refuses, and writes nothing, when the atom does not exist, when the atom's
type is never linked from that kind of file, or when the target is not clear.
An atom that covers several declarations gets one tag on each: run add once
per declaration.`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		isTest, _ := cmd.Flags().GetBool("test")
		kind := "spec"
		if isTest {
			kind = "test"
		}
		msg, err := runLinkAdd(args[0], args[1], kind)
		if err != nil {
			return err
		}
		fmt.Println(msg)
		return nil
	},
}

// splitTarget splits "path/file.go:Name" or "path/file.go:12" into the
// file and the target. A path that exists as given has no target.
func splitTarget(arg string) (string, string) {
	if _, err := os.Stat(arg); err == nil {
		return arg, ""
	}
	if i := strings.Index(arg, ":"); i > 0 {
		return arg[:i], arg[i+1:]
	}
	if i := strings.LastIndex(arg, "#"); i > 0 {
		return arg[:i], arg[i+1:]
	}
	return arg, ""
}

// runLinkAdd places one tag and returns the confirmation line.
//
// @spec-link [[service_atd_links_add]]
func runLinkAdd(atomID, fileArg, kind string) (string, error) {
	file, target := splitTarget(fileArg)

	explorer := exploration.NewExplorer(config.ProjectRoot(), config.DocsDir())
	if err := explorer.Load(false); err != nil {
		return "", fmt.Errorf("failed to load ATD graph: %v", err)
	}
	atomID, err := explorer.CanonicalAtomID(atomID)
	var unknown *workspace.Unknown
	if errors.As(err, &unknown) && unknown.Unlisted == "" {
		return "", fmt.Errorf("atom '%s' does not exist; no tag written%s", unknown.Ref, unknown.DidYouMean("'", "'"))
	}
	if err != nil {
		return "", fmt.Errorf("%w; no tag written", err)
	}
	node, err := explorer.ResolveAtom(atomID)
	if err != nil {
		return "", fmt.Errorf("%w; no tag written", err)
	}
	rel, err := projectRel(explorer.ProjectRoot, file)
	if err != nil {
		return "", err
	}
	abs := filepath.Join(explorer.ProjectRoot, rel)
	content, err := os.ReadFile(abs)
	if err != nil {
		return "", fmt.Errorf("cannot read %s: %v", rel, err)
	}
	opts := links.Options{E2EPatterns: explorer.Config.E2EPaths}
	pre := links.ScanFile(rel, content, opts)
	if !atom.IsCodeLinkable(node.Type) && !pre.IsE2E {
		return "", fmt.Errorf("[[%s]] is a %s atom: those are linked from end-to-end tests only, never from code or unit tests, and %s is not an end-to-end test. Link the RULE, API or MECHANIC atom this code enforces instead; no tag written", atomID, node.Type, rel)
	}
	if kind == "spec" && pre.IsTest {
		return "", fmt.Errorf("%s is a test file: use --test to write a @test-link; no tag written", rel)
	}
	out, tag, err := links.Add(rel, content, target, kind, atomID, opts)
	if err != nil {
		return "", err
	}
	if string(out) == string(content) {
		return fmt.Sprintf("Already linked: @%s-link [[%s]] is on %s at %s:%d", kind, atomID, tag.Where(), rel, tag.Line), nil
	}
	info, _ := os.Stat(abs)
	mode := os.FileMode(0644)
	if info != nil {
		mode = info.Mode()
	}
	if err := os.WriteFile(abs, out, mode); err != nil {
		return "", fmt.Errorf("failed to write %s: %v", rel, err)
	}
	return fmt.Sprintf("Linked: @%s-link [[%s]] on %s at %s:%d (lines %d-%d)", kind, atomID, tag.Where(), rel, tag.Line, tag.Start, tag.End), nil
}

func init() {
	quiet(linksCmd)
	quiet(linksAddCmd)
	rootCmd.AddCommand(linksCmd)
	linksCmd.Flags().String("atom", "", "List every place this atom is linked from")
	linksCmd.Flags().Bool("problems", false, "List every wrong or misplaced tag (exit 2 if any)")
	linksCmd.Flags().Bool("staged", false, "List the wrong or misplaced tags that staged lines add (exit 2 if any); used by the pre-commit hook")
	linksCmd.Flags().Bool("untagged", false, "With files: show only the declarations no tag covers")
	linksCmd.Flags().Bool("json", false, "Print JSON")
	linksCmd.AddCommand(linksAddCmd)
	linksAddCmd.Flags().Bool("test", false, "Write a @test-link instead of a @spec-link")
}
