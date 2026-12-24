package exploration

// Weave rewrites atom files, so every test here runs on a copy of a fixture or
// in a temporary directory.

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"atd-tools/pkg/testutil"
)

func TestRenderRefBlock(t *testing.T) {
	t.Parallel()

	if got := renderRefBlock("dependents", nil); !reflect.DeepEqual(got, []string{"dependents: []"}) {
		t.Errorf("empty refs: got %v, want [dependents: []]", got)
	}

	// Bare ids and already-bracketed refs must both come out single-wrapped.
	got := renderRefBlock("parents", []string{"bare_id", "[[bracketed_id]]"})
	want := []string{"parents:", "  - [[bare_id]]", "  - [[bracketed_id]]"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestRewriteAtomLinks(t *testing.T) {
	t.Parallel()

	write := func(t *testing.T, content string) string {
		t.Helper()
		p := filepath.Join(t.TempDir(), "a.atom.md")
		if err := os.WriteFile(p, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	read := func(t *testing.T, p string) string {
		t.Helper()
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}

	t.Run("rewrites_existing_dependents_block", func(t *testing.T) {
		t.Parallel()
		p := write(t, "---\nid: zz_rw\ndependents:\n  - [[old_dep]]\n---\n# Body\n")
		changed, err := rewriteAtomLinks(p, nil, []string{"new_dep"}, "")
		if err != nil || !changed {
			t.Fatalf("changed=%v err=%v, want true, nil", changed, err)
		}
		got := read(t, p)
		if !strings.Contains(got, "  - [[new_dep]]") || strings.Contains(got, "old_dep") {
			t.Errorf("dependents block not rewritten:\n%s", got)
		}
		if !strings.Contains(got, "# Body") {
			t.Errorf("body lost during rewrite:\n%s", got)
		}
	})

	t.Run("inserts_dependents_when_field_missing", func(t *testing.T) {
		t.Parallel()
		p := write(t, "---\nid: zz_rw\n---\n# Body\n")
		changed, err := rewriteAtomLinks(p, nil, []string{"added_dep"}, "")
		if err != nil || !changed {
			t.Fatalf("changed=%v err=%v, want true, nil", changed, err)
		}
		got := read(t, p)
		if !strings.Contains(got, "dependents:\n  - [[added_dep]]") {
			t.Errorf("dependents block not inserted into frontmatter:\n%s", got)
		}
		// The insertion must land INSIDE the frontmatter, before the closing ---.
		if idx := strings.Index(got, "dependents:"); idx > strings.LastIndex(got, "---") {
			t.Errorf("dependents block inserted after frontmatter end:\n%s", got)
		}
	})

	t.Run("updates_parents_when_provided", func(t *testing.T) {
		t.Parallel()
		p := write(t, "---\nid: zz_rw\nparents:\n  - [[old_parent]]\ndependents: []\n---\n")
		changed, err := rewriteAtomLinks(p, []string{"[[proj:new_parent]]"}, nil, "")
		if err != nil || !changed {
			t.Fatalf("changed=%v err=%v, want true, nil", changed, err)
		}
		got := read(t, p)
		if !strings.Contains(got, "  - [[proj:new_parent]]") || strings.Contains(got, "old_parent") {
			t.Errorf("parents block not rewritten:\n%s", got)
		}
	})

	t.Run("no_frontmatter_is_a_silent_noop", func(t *testing.T) {
		t.Parallel()
		content := "# Just a markdown file, no frontmatter\n"
		p := write(t, content)
		changed, err := rewriteAtomLinks(p, nil, []string{"dep"}, "")
		if err != nil || changed {
			t.Fatalf("changed=%v err=%v, want false, nil (files without frontmatter are skipped, not errored)", changed, err)
		}
		if got := read(t, p); got != content {
			t.Errorf("file without frontmatter was modified:\n%s", got)
		}
	})

	t.Run("identical_content_reports_unchanged", func(t *testing.T) {
		t.Parallel()
		p := write(t, "---\nid: zz_rw\ndependents:\n  - [[dep_a]]\n---\n")
		changed, err := rewriteAtomLinks(p, nil, []string{"dep_a"}, "")
		if err != nil || changed {
			t.Fatalf("changed=%v err=%v, want false, nil (rewrite producing identical bytes must not report a change)", changed, err)
		}
	})

	t.Run("missing_file_errors", func(t *testing.T) {
		t.Parallel()
		if _, err := rewriteAtomLinks(filepath.Join(t.TempDir(), "absent.atom.md"), nil, nil, ""); err == nil {
			t.Error("expected an error for a nonexistent file")
		}
	})
}

// TestWeave_IdempotentOnConsistentFixture pins that
// fixture_project's checked-in frontmatter is already fully woven: a weave
// pass over an untouched sandbox copy must rewrite zero files. This is the
// property that makes the fixture safe to share across the suite — any
// change to the fixture or to weave's rendering that breaks it shows up
// here, not as mysterious churn in unrelated tests.
func TestWeave_IdempotentOnConsistentFixture(t *testing.T) {
	t.Parallel()
	sb := testutil.Sandbox(t, "fixture_project")
	explorer := loadExplorerFromSandbox(t, sb)

	res := sb.Run(explorer.Weave)
	if res.Err != nil {
		t.Fatalf("Weave: %v", res.Err)
	}
	if !strings.Contains(res.Output, "Updated 0 files") {
		t.Errorf("expected a no-op weave over the already-consistent fixture, got: %q", res.Output)
	}
}

// TestWeave_PropagatesNewParentIntoDependents adds a new atom
// whose parents: names api_zzfix_beta, then weaves: api_zzfix_beta's file
// must gain the new atom in its dependents block (alongside the existing
// mech_zzfix_gamma), and exactly one file must be reported updated.
func TestWeave_PropagatesNewParentIntoDependents(t *testing.T) {
	t.Parallel()
	sb := testutil.Sandbox(t, "fixture_project")

	newAtom := "---\nid: mech_zzfix_delta\nhuman_name: \"zzfix Delta Mechanic\"\ntype: MECHANIC\nstatus: DRAFT\nlayer: IMPLEMENTATION\nparents:\n  - [[api_zzfix_beta]]\ndependents: []\n---\n\n# zzfix Delta Mechanic\n"
	if err := os.WriteFile(filepath.Join(sb.DocsDir, "mech_zzfix_delta.atom.md"), []byte(newAtom), 0644); err != nil {
		t.Fatal(err)
	}

	explorer := loadExplorerFromSandbox(t, sb)
	res := sb.Run(explorer.Weave)
	if res.Err != nil {
		t.Fatalf("Weave: %v", res.Err)
	}
	if !strings.Contains(res.Output, "Updated 1 files") {
		t.Errorf("expected exactly api_zzfix_beta's file to be rewritten, got: %q", res.Output)
	}

	beta, err := os.ReadFile(filepath.Join(sb.DocsDir, "api_zzfix_beta.atom.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"  - [[mech_zzfix_delta]]", "  - [[mech_zzfix_gamma]]"} {
		if !strings.Contains(string(beta), want) {
			t.Errorf("api_zzfix_beta's dependents missing %q after weave:\n%s", want, beta)
		}
	}

	// In-memory graph must reflect the same propagation.
	if deps := explorer.Graph.Atoms["api_zzfix_beta"].Dependents; len(deps) != 2 {
		t.Errorf("expected 2 in-memory dependents on api_zzfix_beta after weave, got %v", deps)
	}
}

// TestWeave_StripsGovernanceLinks pins weave's repair half of the
// governance graph-isolation rule (ATD.md §1.4, the rule `atd lint` reports on):
// a CONTRACT/VISION named as someone's parent is dropped from that parents:
// block, a governance atom's own parents: are emptied, and neither side is left
// with a dependents: entry for the removed edge. Every removal is named in the
// result text — weave rewrites files in place, so nothing is dropped silently.
// @test-link [[rule_atd_governance_graph_isolation]]
func TestWeave_StripsGovernanceLinks(t *testing.T) {
	t.Parallel()
	sb := testutil.Sandbox(t, "fixture_project")

	mk := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(sb.DocsDir, name), []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	// contract_zzgov itself points UP at an ordinary atom (forbidden), and
	// rule_zzgov points at the contract (also forbidden).
	mk("contract_zzgov.atom.md", "---\nid: contract_zzgov\nhuman_name: \"zzgov Contract\"\ntype: CONTRACT\nstatus: STABLE\nlayer: BUSINESS\nparents:\n  - [[api_zzfix_beta]]\ndependents: []\n---\n\n# zzgov Contract\n")
	mk("rule_zzgov.atom.md", "---\nid: rule_zzgov\nhuman_name: \"zzgov Rule\"\ntype: RULE\nstatus: DRAFT\nlayer: BUSINESS\nparents:\n  - [[contract_zzgov]]\n  - [[api_zzfix_beta]]\ndependents: []\n---\n\n# zzgov Rule\n")

	explorer := loadExplorerFromSandbox(t, sb)
	res := sb.Run(explorer.Weave)
	if res.Err != nil {
		t.Fatalf("Weave: %v", res.Err)
	}

	read := func(name string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(sb.DocsDir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}

	contract := read("contract_zzgov.atom.md")
	if !strings.Contains(contract, "parents: []") {
		t.Errorf("governance atom's own parents: were not emptied:\n%s", contract)
	}
	if !strings.Contains(contract, "dependents: []") {
		t.Errorf("governance atom gained dependents from the stripped edge:\n%s", contract)
	}

	rule := read("rule_zzgov.atom.md")
	if strings.Contains(rule, "contract_zzgov") {
		t.Errorf("parent ref to the governance atom was not stripped:\n%s", rule)
	}
	// The legitimate parent must survive the surgery untouched.
	if !strings.Contains(rule, "  - [[api_zzfix_beta]]") {
		t.Errorf("non-governance parent was lost during the strip:\n%s", rule)
	}

	// api_zzfix_beta keeps rule_zzgov (a real edge) but must NOT list the
	// contract, whose forbidden parents: entry was dropped.
	beta := read("api_zzfix_beta.atom.md")
	if !strings.Contains(beta, "  - [[rule_zzgov]]") {
		t.Errorf("legitimate dependent missing from api_zzfix_beta:\n%s", beta)
	}
	if strings.Contains(beta, "contract_zzgov") {
		t.Errorf("api_zzfix_beta gained a dependents entry for the governance atom:\n%s", beta)
	}

	for _, want := range []string{
		"Removed 2 forbidden governance link(s)",
		"contract_zzgov (CONTRACT) parents: [[api_zzfix_beta]]",
		"rule_zzgov parents: [[contract_zzgov]]",
	} {
		if !strings.Contains(res.Output, want) {
			t.Errorf("weave output missing %q, got:\n%s", want, res.Output)
		}
	}
}

// TestWeave_LeavesCleanParentsUntouched guards the conservative
// half of the strip: when no forbidden link exists, weave must not touch any
// parents: block at all (it passes nil through to rewriteAtomLinks), so an
// already-consistent corpus does not churn its parent ordering on every run.
// @test-link [[rule_atd_governance_graph_isolation]]
func TestWeave_LeavesCleanParentsUntouched(t *testing.T) {
	t.Parallel()
	sb := testutil.Sandbox(t, "fixture_project")

	contract := "---\nid: contract_zzclean\nhuman_name: \"zzclean Contract\"\ntype: CONTRACT\nstatus: STABLE\nlayer: BUSINESS\nparents: []\ndependents: []\n---\n\n# zzclean Contract\n"
	if err := os.WriteFile(filepath.Join(sb.DocsDir, "contract_zzclean.atom.md"), []byte(contract), 0644); err != nil {
		t.Fatal(err)
	}

	explorer := loadExplorerFromSandbox(t, sb)
	res := sb.Run(explorer.Weave)
	if res.Err != nil {
		t.Fatalf("Weave: %v", res.Err)
	}
	if !strings.Contains(res.Output, "Updated 0 files") {
		t.Errorf("a governance-clean corpus must weave as a no-op, got: %q", res.Output)
	}
	if strings.Contains(res.Output, "Removed") {
		t.Errorf("nothing should have been stripped, got: %q", res.Output)
	}
}

// weaveIn weaves the project at a directory below root and returns what weave
// says.
func weaveIn(t *testing.T, root, project string) string {
	t.Helper()
	out, err := loadExplorer(t, filepath.Join(root, project)).Weave()
	if err != nil {
		t.Fatalf("Weave: %v", err)
	}
	return out
}

func contents(t *testing.T, root string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(path)
		rel, _ := filepath.Rel(root, path)
		files[filepath.ToSlash(rel)] = string(b)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// The type of the atom a parent means decides, in its own project: a governance
// atom of another project is refused as one of this project is, and an atom that
// only shares its ID with one is not.
//
// @test-link [[rule_atd_governance_graph_isolation]]
func TestWeaveWorkspace_StripsCrossProjectGovernanceParent(t *testing.T) {
	testutil.SnapshotConfigLocked(t)
	root := t.TempDir()
	atomFile := func(id, atomType, parents string) string {
		return fmt.Sprintf("---\nid: %s\ntype: %s\nparents:%s\ndependents: []\n---\n", id, atomType, parents)
	}
	writeTestFile(t, root, ".atd.workspace", `{"projects": [
		{"name": "zzgov_a", "path": "./zzgov_a"}, {"name": "zzgov_b", "path": "./zzgov_b"}]}`)
	writeTestFile(t, root, "zzgov_a/docs/vision_zzgov.atom.md", atomFile("vision_zzgov", "VISION", " []"))
	writeTestFile(t, root, "zzgov_a/docs/twin_zzgov.atom.md", atomFile("twin_zzgov", "RULE", " []"))
	writeTestFile(t, root, "zzgov_b/docs/twin_zzgov.atom.md", atomFile("twin_zzgov", "CONTRACT", " []"))
	writeTestFile(t, root, "zzgov_b/docs/child_zzgov.atom.md",
		atomFile("child_zzgov", "RULE", "\n  - [[zzgov_a:vision_zzgov]]\n  - [[zzgov_a:twin_zzgov]]"))

	out := weaveIn(t, root, "zzgov_b")
	if !strings.Contains(out, "child_zzgov parents: [[zzgov_a:vision_zzgov]]") || strings.Contains(out, "twin_zzgov") {
		t.Errorf("weave says:\n%s", out)
	}
	child := contents(t, root)["zzgov_b/docs/child_zzgov.atom.md"]
	if !strings.Contains(child, "parents:\n  - [[zzgov_a:twin_zzgov]]\ndependents: []") {
		t.Errorf("child:\n%s", child)
	}
}

// A weave writes the atoms of its own project only. A plain parent that only
// another project has stays as written, and so does every dependent of another
// project, whether it can be read or not.
//
// @test-link [[mechanic_atd_weave]]
// @test-link [[specification_atd_atom_reference]]
func TestWeaveWorkspace_LeavesTheOtherProjectsAndTheirDependents(t *testing.T) {
	testutil.SnapshotConfigLocked(t)
	root := t.TempDir()
	atomFile := func(id, parents, dependents string) string {
		return fmt.Sprintf("---\nid: %s\nparents:%s\ndependents:%s\n---\n", id, parents, dependents)
	}
	writeTestFile(t, root, ".atd.workspace", `{"projects": [
		{"name": "zzweave_a", "path": "./zzweave_a"}, {"name": "zzweave_b", "path": "./zzweave_b"}, {"name": "away", "path": "./away"}]}`)
	others := "\n  - [[away:phantom]]\n  - [[zzghost:phantom]]\n  - [[zzweave_b:child]]\n  - [[zzweave_b:gone]]"
	writeTestFile(t, root, "zzweave_a/docs/both.atom.md", atomFile("both", " []", others+"\n  - [[zzweave_a:only_a]]\n  - [[old]]"))
	writeTestFile(t, root, "zzweave_a/docs/only_a.atom.md", atomFile("only_a", "\n  - [[zzweave_a:both]]", " []"))
	writeTestFile(t, root, "zzweave_b/docs/both.atom.md", atomFile("both", " []", " []"))
	writeTestFile(t, root, "zzweave_b/docs/child.atom.md", atomFile("child", "\n  - [[both]]\n  - [[only_a]]\n  - [[zzweave_a:both]]", " []"))
	want := contents(t, root)

	out := weaveIn(t, root, "zzweave_a")
	// Dependents are sorted by the text of the reference.
	want["zzweave_a/docs/both.atom.md"] = atomFile("both", " []",
		"\n  - [[away:phantom]]\n  - [[only_a]]\n  - [[zzghost:phantom]]\n  - [[zzweave_b:child]]\n  - [[zzweave_b:gone]]")
	if got := contents(t, root); !reflect.DeepEqual(got, want) {
		t.Errorf("after a weave in a:\n%v\nwant\n%v", got, want)
	}
	for _, kept := range []string{"away:phantom", "zzghost:phantom", "zzweave_b:child", "zzweave_b:gone"} {
		if !strings.Contains(out, kept) {
			t.Errorf("weave doesn't name %s:\n%s", kept, out)
		}
	}

	weaveIn(t, root, "zzweave_b")
	want["zzweave_b/docs/both.atom.md"] = atomFile("both", " []", "\n  - [[child]]")
	if got := contents(t, root); !reflect.DeepEqual(got, want) {
		t.Errorf("after a weave in b:\n%v\nwant\n%v", got, want)
	}
}
