package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"atd-tools/config"
	"atd-tools/pkg/atom"
	"atd-tools/pkg/exploration"
	"atd-tools/pkg/workspace"
	"github.com/spf13/cobra"
)

// canonicalAtomTypes is the union of every atom type ATD.md sanctions: the 11
// consolidated types from §1.3 (plus the USER_STORY synonyms USECASE/WORKFLOW)
// and the additional "typical types" named in the §1.5 layer sections
// (SERVICE/DATA/BUILD/USAGE/SPECIFICATION). Kept deliberately permissive so lint
// flags only genuine typos/garbage, not the SERVICE/USAGE-vs-§1.3 tension, which
// is a spec-reconciliation decision rather than a per-atom defect.
var canonicalAtomTypes = map[string]bool{
	"CONTRACT": true, "VISION": true, "REQUIREMENT": true, "USER_STORY": true,
	"USECASE": true, "WORKFLOW": true, "RULE": true, "DOMAIN": true,
	"MECHANIC": true, "MODULE": true, "ENTITY": true, "API": true, "UI": true,
	"SERVICE": true, "DATA": true, "BUILD": true, "USAGE": true, "SPECIFICATION": true,
}

// formatRefs renders atom references back in their [[id]] wiki-link form for
// error messages, matching how they read in the source frontmatter.
func formatRefs(refs []string) string {
	out := make([]string, 0, len(refs))
	for _, r := range refs {
		out = append(out, "[["+strings.TrimSpace(r)+"]]")
	}
	return strings.Join(out, ", ")
}

// @spec-link [[service_atd_lint]]
var lintCmd = &cobra.Command{
	Use:   "lint [dir]",
	Short: "Structurally validate ATD atoms",
	Long: `lint performs a fast, deterministic check across all ATD atoms in the documentation directory.
It verifies mandatory fields, enums (Layer, Priority, Status), section non-emptiness, broken reference resolution,
superseded_by chains, and atom self-sufficiency (no links to outside documents beyond parents/dependents and
@spec-link/@test-link tags). Links that still point at a DEPRECATED atom are reported as warnings.

It also reads the @spec-link/@test-link tags in the code: a tag that names an atom that does not exist is an
error; tags attached to no declaration (file-wide) and tags linking a REQUIREMENT, USER_STORY, VISION or
CONTRACT atom outside an end-to-end test are counted as warnings ('atd links --problems' lists them).`,
	RunE: func(cmd *cobra.Command, args []string) error {
		dir := config.DocsDir()
		if len(args) > 0 {
			dir = args[0]
		}

		out, err := runLint(dir)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Lint Errors Found:")
			fmt.Print(out)
			os.Exit(1)
		}
		if out != "" {
			fmt.Println(out)
		}
		fmt.Println("All atoms passed structural validation.")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(lintCmd)
}

// selfSufficiencyAllowed is the set of atom references an atom may name in
// its own prose: itself and its declared parents:/dependents:.
//
// @spec-link [[rule_atd_atom_self_sufficiency]]
func selfSufficiencyAllowed(a atom.AtomData) map[string]bool {
	allowed := map[string]bool{}
	if a.ID != "" {
		allowed[a.ID] = true
	}
	for _, refs := range [][]string{a.Parents, a.Dependents} {
		for _, r := range refs {
			allowed[strings.TrimSpace(r)] = true
		}
	}
	return allowed
}

// lintedAtoms reads every atom under dir: the project's own under its docs path,
// or those of the directory named on the command line.
func lintedAtoms(dir string) ([]atom.AtomData, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	project, err := workspace.With(config.ProjectRoot(), abs, config.Snapshot())
	if err != nil {
		return nil, err
	}
	files, err := project.Atoms()
	if err != nil {
		return nil, err
	}
	var atoms []atom.AtomData
	for _, f := range files {
		a, err := atom.Parse(f.Path)
		if err != nil {
			return nil, fmt.Errorf("failed to parse %s: %w", f.Path, err)
		}
		atoms = append(atoms, a)
	}
	return atoms, nil
}

func runLint(dir string) (string, error) {
	atoms, err := lintedAtoms(dir)
	if err != nil {
		return "", err
	}

	var errors []string
	explorer := exploration.NewExplorer(config.ProjectRoot(), config.DocsDir())
	if err := explorer.Load(false); err != nil {
		return "", fmt.Errorf("failed to load explorer: %w", err)
	}

	// Governance atoms (CONTRACT/VISION, ATD.md §1.4) are read for governance,
	// never linked as structural ancestry — they sit outside the ancestry graph
	// entirely: no atom may name one in its parents:/dependents:, and a
	// governance atom declares neither of its own. Build the set of governance
	// atom IDs before the main validation loop so every atom's link fields can
	// be checked against it.
	governanceAtomIDs := map[string]bool{}
	for _, a := range atoms {
		if atom.IsGovernanceType(a.Type) && a.ID != "" {
			governanceAtomIDs[a.ID] = true
		}
	}

	// Index local atoms by id so superseded_by chains and links to
	// DEPRECATED atoms can be checked.
	// @spec-link [[specification_atd_atom_retirement]]
	localAtoms := map[string]atom.AtomData{}
	for _, a := range atoms {
		if a.ID != "" {
			localAtoms[a.ID] = a
		}
	}
	supersessionLookup := func(id string) (string, string, bool) {
		if a, ok := localAtoms[id]; ok {
			return a.Status, a.SupersededBy, true
		}
		return "", "", false
	}
	// resolve finds a reference among the atoms linted, then where the project does.
	resolve := func(ref string) error {
		if _, ok := localAtoms[ref]; ok {
			return nil
		}
		_, err := explorer.ResolveAtom(ref)
		return err
	}
	// deprecatedNote returns, for a reference to a DEPRECATED local atom, the
	// warning suffix naming its replacement when known.
	deprecatedNote := func(ref string) (string, bool) {
		if strings.Contains(ref, ":") {
			return "", false
		}
		target, ok := localAtoms[strings.TrimSpace(ref)]
		if !ok || !atom.IsDeprecated(target.Status) {
			return "", false
		}
		if target.SupersededBy == "" {
			return "no replacement named", true
		}
		if live, err := atom.ResolveSuccessor(target.SupersededBy, supersessionLookup); err == nil {
			return "superseded by [[" + live + "]]", true
		}
		return "superseded by [[" + target.SupersededBy + "]]", true
	}
	var warnings []string

	for _, a := range atoms {
		var atomErrors []string

		// Mandatory Fields
		if a.ID == "" {
			atomErrors = append(atomErrors, "Missing mandatory field: id")
		}
		if a.HumanName == "" {
			atomErrors = append(atomErrors, "Missing mandatory field: human_name")
		}
		if a.Type == "" {
			atomErrors = append(atomErrors, "Missing mandatory field: type")
		} else if !canonicalAtomTypes[strings.ToUpper(strings.TrimSpace(a.Type))] {
			atomErrors = append(atomErrors, fmt.Sprintf("Non-canonical type: %s (see ATD.md §1.3/§1.5)", a.Type))
		}
		if a.Layer == "" {
			atomErrors = append(atomErrors, "Missing mandatory field: layer")
		} else {
			if a.Layer != "BUSINESS" && a.Layer != "ARCHITECTURE" && a.Layer != "IMPLEMENTATION" {
				atomErrors = append(atomErrors, fmt.Sprintf("Invalid layer enum: %s", a.Layer))
			}
		}

		if a.Version == "" {
			atomErrors = append(atomErrors, "Missing mandatory field: version")
		}
		if a.Status == "" {
			atomErrors = append(atomErrors, "Missing mandatory field: status")
		} else if !atom.IsKnownStatus(a.Status) {
			atomErrors = append(atomErrors, fmt.Sprintf("Invalid status enum: %s (expected one of %s)", a.Status, strings.Join(atom.KnownStatuses, ", ")))
		}
		if a.SupersededBy != "" {
			if a.SupersededBy == a.ID {
				atomErrors = append(atomErrors, "superseded_by names the atom itself")
			} else if end, err := atom.ResolveSuccessor(a.SupersededBy, supersessionLookup); err != nil {
				atomErrors = append(atomErrors, err.Error())
			} else if strings.Contains(end, ":") {
				// Another project's atom: lint checks that it resolves and is
				// live; its own chain is that project's lint.
				if target, err := explorer.ResolveAtom(end); err != nil {
					atomErrors = append(atomErrors, fmt.Sprintf("Unresolved superseded_by link: [[%s]]", end))
				} else if atom.IsDeprecated(target.Status) {
					atomErrors = append(atomErrors, fmt.Sprintf("superseded_by chain ends at DEPRECATED atom [[%s]] in another project", end))
				}
			}
		}

		// Links from a live atom to a DEPRECATED one are warnings: the
		// DEPRECATED atom's file is deleted in a later commit.
		if !atom.IsDeprecated(a.Status) {
			for field, refs := range map[string][]string{"parent": a.Parents, "dependent": a.Dependents} {
				for _, r := range refs {
					if note, dep := deprecatedNote(r); dep {
						warnings = append(warnings, fmt.Sprintf("  - [%s] %s link to DEPRECATED atom [[%s]]: %s", a.ID, field, strings.TrimSpace(r), note))
					}
				}
			}
		}
		if a.Priority == "" {
			atomErrors = append(atomErrors, "Missing mandatory field: priority")
		} else {
			if a.Priority != "1" && a.Priority != "2" && a.Priority != "3" && a.Priority != "4" && a.Priority != "5" && a.Priority != "CORE" {
				atomErrors = append(atomErrors, fmt.Sprintf("Invalid priority enum: %s", a.Priority))
			}
		}

		// Sections
		if strings.TrimSpace(a.Intent) == "" {
			atomErrors = append(atomErrors, "Missing mandatory section: ## INTENT")
		}
		if strings.TrimSpace(a.Logic) == "" {
			atomErrors = append(atomErrors, "Missing mandatory section: ## THE RULE / LOGIC")
		}
		if strings.TrimSpace(a.Interface) == "" {
			atomErrors = append(atomErrors, "Missing mandatory section: ## TECHNICAL INTERFACE")
		}
		if strings.TrimSpace(a.Expectation) == "" {
			atomErrors = append(atomErrors, "Missing mandatory section: ## EXPECTATION")
		}

		// Graph isolation of governance atoms (§1.4): CONTRACT/VISION gate change
		// from the side, so they are neither an ancestor nor a descendant of any
		// atom. Their own parents:/dependents: must be empty. (The dependents:
		// side is weave-derived, so a non-empty one here always mirrors a
		// parents: violation flagged on the offending atom below.)
		if atom.IsGovernanceType(a.Type) {
			if len(a.Parents) > 0 {
				atomErrors = append(atomErrors, fmt.Sprintf("CONTRACT/VISION declares parents: %s -- governance atoms sit outside the ancestry graph and must declare none (ATD.md §1.4)", formatRefs(a.Parents)))
			}
			if len(a.Dependents) > 0 {
				atomErrors = append(atomErrors, fmt.Sprintf("CONTRACT/VISION declares dependents: %s -- governance atoms sit outside the ancestry graph and must declare none (ATD.md §1.4)", formatRefs(a.Dependents)))
			}
		}

		// Links
		for _, p := range a.Parents {
			cleanP := strings.TrimSpace(p)
			if err := resolve(cleanP); err != nil {
				if err == workspace.ErrUnknownProject {
					atomErrors = append(atomErrors, fmt.Sprintf("Unresolved parent link (unknown project): [[%s]]", p))
				} else {
					atomErrors = append(atomErrors, fmt.Sprintf("Unresolved parent link: [[%s]]", p))
				}
			}
			if governanceAtomIDs[atom.BareAtomID(cleanP)] {
				atomErrors = append(atomErrors, fmt.Sprintf("CONTRACT/VISION referenced as parent: [[%s]] -- governance atoms are read for governance, never linked as structural ancestry (ATD.md §1.4)", p))
			}
		}
		for _, p := range a.Dependents {
			cleanP := strings.TrimSpace(p)
			if err := resolve(cleanP); err != nil {
				if err == workspace.ErrUnknownProject {
					atomErrors = append(atomErrors, fmt.Sprintf("Unresolved dependent link (unknown project): [[%s]]", p))
				} else {
					atomErrors = append(atomErrors, fmt.Sprintf("Unresolved dependent link: [[%s]]", p))
				}
			}
			if governanceAtomIDs[atom.BareAtomID(cleanP)] {
				atomErrors = append(atomErrors, fmt.Sprintf("CONTRACT/VISION referenced as dependent: [[%s]] -- governance atoms are read for governance, never linked as structural ancestry (ATD.md §1.4)", p))
			}
		}

		// Self-sufficiency: the only links an atom may carry are its
		// structural edges (parents:, dependents:, @spec-link/@test-link).
		// Any other pointer to a document outside the atom is flagged.
		if raw, err := os.ReadFile(a.FilePath); err == nil {
			for _, f := range atom.FindOutsideReferences(string(raw), selfSufficiencyAllowed(a)) {
				atomErrors = append(atomErrors, f+" -- an atom must stand on its own; write the reasoning into the atom instead of pointing elsewhere")
			}
		}

		// Traceability (Missing Proof)
		hasImplementation := false
		for _, sl := range explorer.SpecLinks {
			if sl.AtomID == a.ID {
				hasImplementation = true
				break
			}
		}
		hasTest := false
		for _, tl := range explorer.TestLinks {
			if tl.AtomID == a.ID {
				hasTest = true
				break
			}
		}

		if hasImplementation && !hasTest && a.Layer == "IMPLEMENTATION" {
			atomErrors = append(atomErrors, "Traceability Gap: Found @spec-link in implementation but 0 @test-link (Missing Proof)")
		}

		if len(atomErrors) > 0 {
			id := a.ID
			if id == "" {
				id = filepath.Base(a.FilePath)
			}
			errors = append(errors, fmt.Sprintf("[%s]", id))
			for _, errStr := range atomErrors {
				errors = append(errors, "  - "+errStr)
			}
		}
	}

	// Project governance (§1.4): a project must have exactly ONE CONTRACT and one
	// VISION atom. Uniqueness (>1) is always a violation. Presence is required
	// only once the corpus contains at least one BUSINESS-layer atom, since
	// CONTRACT/VISION exist to gate BUSINESS-layer evolution — an architecture- or
	// implementation-only fixture is legitimately exempt.
	var contractCount, visionCount, businessCount int
	for _, a := range atoms {
		switch strings.ToUpper(strings.TrimSpace(a.Type)) {
		case "CONTRACT":
			contractCount++
		case "VISION":
			visionCount++
		}
		if strings.ToUpper(strings.TrimSpace(a.Layer)) == "BUSINESS" {
			businessCount++
		}
	}
	var govErrors []string
	if contractCount > 1 {
		govErrors = append(govErrors, fmt.Sprintf("Multiple CONTRACT atoms (%d); exactly one required (ATD.md §1.4)", contractCount))
	}
	if visionCount > 1 {
		govErrors = append(govErrors, fmt.Sprintf("Multiple VISION atoms (%d); exactly one required (ATD.md §1.4)", visionCount))
	}
	if businessCount > 0 {
		if contractCount == 0 {
			govErrors = append(govErrors, "Missing CONTRACT atom (ATD.md §1.4: exactly one required per project with BUSINESS atoms)")
		}
		if visionCount == 0 {
			govErrors = append(govErrors, "Missing VISION atom (ATD.md §1.4: exactly one required per project with BUSINESS atoms)")
		}
	}
	if len(govErrors) > 0 {
		errors = append(errors, "[PROJECT GOVERNANCE]")
		for _, e := range govErrors {
			errors = append(errors, "  - "+e)
		}
	}

	for _, sl := range explorer.SpecLinks {
		if note, dep := deprecatedNote(sl.AtomID); dep {
			warnings = append(warnings, fmt.Sprintf("  - %s:%d @spec-link to DEPRECATED atom [[%s]]: %s", sl.FilePath, sl.Line, sl.AtomID, note))
		}
	}
	for _, tl := range explorer.TestLinks {
		if note, dep := deprecatedNote(tl.AtomID); dep {
			warnings = append(warnings, fmt.Sprintf("  - %s:%d @test-link to DEPRECATED atom [[%s]]: %s", tl.TestFile, tl.Line, tl.AtomID, note))
		}
	}
	if len(warnings) > 0 {
		sort.Strings(warnings)
		warnings = append([]string{"[WARNINGS: links to DEPRECATED atoms]"}, warnings...)
	}

	// Link tags. A tag that names no atom is an error: it claims a link
	// that does not exist. Misplaced tags (file-wide, or linking an atom
	// type that code never links) are counted as warnings here, because
	// projects carry thousands of them from before the rule; the ones a
	// change adds are refused by `atd check` and by the pre-commit hook.
	// @spec-link [[rule_atd_unknown_atom_tags_are_reported]]
	problemCount := map[string]int{}
	var unknown []string
	for _, p := range explorer.LinkProblems() {
		problemCount[p.Code]++
		if p.Code == exploration.ProblemUnknownAtom {
			unknown = append(unknown, "  - "+p.String())
		}
	}
	if len(unknown) > 0 {
		errors = append(errors, "[LINK TAGS]")
		errors = append(errors, unknown...)
	}
	var placement []string
	if n := problemCount[exploration.ProblemFileWide]; n > 0 {
		placement = append(placement, fmt.Sprintf("  - %d file-wide tags: attached to no declaration", n))
	}
	if n := problemCount[exploration.ProblemTypeNotCode]; n > 0 {
		placement = append(placement, fmt.Sprintf("  - %d tags link a REQUIREMENT, USER_STORY, VISION or CONTRACT atom outside an end-to-end test", n))
	}
	if n := problemCount[exploration.ProblemUnsure]; n > 0 {
		placement = append(placement, fmt.Sprintf("  - %d tags in files whose declarations could not be read", n))
	}
	if n := len(explorer.Unchecked); n > 0 {
		placement = append(placement, fmt.Sprintf("  - %d tags name an atom of another project (project:id); not checked, no workspace is loaded", n))
	}
	if len(placement) > 0 {
		warnings = append(warnings, "[WARNINGS: link placement -- `atd links --problems` lists them]")
		warnings = append(warnings, placement...)
	}

	if len(errors) > 0 {
		return strings.Join(append(errors, warnings...), "\n"), fmt.Errorf("linting failed")
	}

	return strings.Join(warnings, "\n"), nil
}
