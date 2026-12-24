package exploration

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"atd-tools/pkg/testutil"
	"atd-tools/pkg/workspace"
)

// A reference in a file is the exact ID; an ID typed on the command line may
// start with a type too many.
//
// @test-link [[specification_atd_atom_reference]]
func TestResolveAtom_ExactInFilesLenientWhenTyped(t *testing.T) {
	t.Parallel()
	explorer := loadExplorerFromSandbox(t, testutil.Sandbox(t, "fixture_project"))

	node, err := explorer.ResolveAtom("api_zzfix_beta")
	if err != nil || node.ID != "api_zzfix_beta" {
		t.Fatalf("ResolveAtom(exact) = %+v, %v", node, err)
	}
	_, err = explorer.ResolveAtom("rule_api_zzfix_beta")
	if err == nil || !strings.HasSuffix(err.Error(), "atom 'rule_api_zzfix_beta' not found (did you mean 'api_zzfix_beta'?)") {
		t.Errorf("ResolveAtom(prefixed) = %v, want the right ID suggested", err)
	}
	if _, ok := explorer.ResolveTagID("rule_api_zzfix_beta"); ok {
		t.Error("a tag with a redundant type names an atom")
	}
	for _, typed := range []string{"api_zzfix_beta", "rule_api_zzfix_beta", "[[api_zzfix_beta]]"} {
		if id, err := explorer.CanonicalAtomID(typed); err != nil || id != "api_zzfix_beta" {
			t.Errorf("CanonicalAtomID(%s) = %q, %v", typed, id, err)
		}
	}

	const nonsense = "api_zzfix_does_not_exist_at_all"
	_, inFile := explorer.ResolveAtom(nonsense)
	_, typed := explorer.CanonicalAtomID(nonsense)
	for _, err := range []error{inFile, typed} {
		if err == nil || !strings.Contains(err.Error(), nonsense) || strings.Contains(err.Error(), "did you mean") {
			t.Errorf("a nonexistent ID: %v", err)
		}
	}
	// A typo gets the closest ID.
	if _, err := explorer.ResolveAtom("api_zzfix_betta"); err == nil || !strings.Contains(err.Error(), "did you mean 'api_zzfix_beta'?") {
		t.Errorf("a typo: %v", err)
	}
}

// The projects a and b have the same atom, c has only its own.
//
// @test-link [[specification_atd_atom_reference]]
func TestResolveAtom_AmongProjectsThatShareAnID(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeTestFile(t, root, ".atd.workspace", `{"projects": [
		{"name": "a", "path": "a"}, {"name": "b", "path": "b"}, {"name": "c", "path": "c"}]}`)
	writeTestFile(t, root, "a/docs/both.atom.md", "---\nid: both\nhuman_name: a's\n---\n")
	writeTestFile(t, root, "b/docs/both.atom.md", "---\nid: both\nhuman_name: b's\n---\n")
	writeTestFile(t, root, "b/docs/only_b.atom.md", "---\nid: only_b\n---\n")
	writeTestFile(t, root, "c/docs/req_local.atom.md", "---\nid: req_local\n---\n")
	a, b, c := loadExplorer(t, filepath.Join(root, "a")), loadExplorer(t, filepath.Join(root, "b")), loadExplorer(t, filepath.Join(root, "c"))

	for _, want := range []struct {
		in       *Explorer
		ref      string
		name, id string
	}{
		{a, "both", "a's", "both"}, {b, "both", "b's", "both"},
		{a, "b:both", "b's", "b:both"}, {b, "b:both", "b's", "both"},
		{c, "a:both", "a's", "a:both"}, {c, "b:both", "b's", "b:both"},
	} {
		node, err := want.in.ResolveAtom(want.ref)
		if err != nil || node.HumanName != want.name {
			t.Errorf("%s: %+v, %v, want %s", want.ref, node, err, want.name)
		}
		if id, ok := want.in.ResolveTagID(want.ref); !ok || id != want.id {
			t.Errorf("ResolveTagID(%s) = %s, want %s", want.ref, id, want.id)
		}
	}
	if len(c.Graph.Atoms) != 1 {
		t.Errorf("another project's atom entered the graph: %v", testutil.SortedKeys(c.Graph.Atoms))
	}

	for ref, instead := range map[string][]string{
		"both": {"a:both", "b:both"}, "only_b": {"b:only_b"}, "a:only_b": {"b:only_b"}, "rule_only_b": {"b:only_b"},
		"requirement_req_local": {"req_local"}, "totally_bogus_atom_id_xyz": nil,
	} {
		_, err := c.ResolveAtom(ref)
		var unknown *workspace.Unknown
		if !errors.As(err, &unknown) || !slices.Equal(unknown.Instead, instead) {
			t.Errorf("%s: %v, want %q instead", ref, err, instead)
		}
	}
	if id, err := c.CanonicalAtomID("requirement_req_local"); err != nil || id != "req_local" {
		t.Errorf("CanonicalAtomID = %s, %v", id, err)
	}
	if _, err := c.CanonicalAtomID("only_b"); err == nil || !strings.Contains(err.Error(), "'b:only_b'") {
		t.Errorf("a typed ID fell through to another project: %v", err)
	}
}
