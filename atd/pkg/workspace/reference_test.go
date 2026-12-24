package workspace_test

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"atd-tools/pkg/workspace"
)

func references(t *testing.T, p *workspace.Project) *workspace.References {
	t.Helper()
	atoms, err := p.Atoms()
	if err != nil {
		t.Fatal(err)
	}
	refs, err := workspace.NewReferences(p, atoms)
	if err != nil {
		t.Fatal(err)
	}
	return refs
}

// meaning words what a reference means: the atom's file from the root, or why
// there is none.
func meaning(root string, refs *workspace.References, a workspace.Atom, err error) string {
	var unknown *workspace.Unknown
	var unchecked *workspace.NotChecked
	switch {
	case errors.As(err, &unknown):
		return "unknown" + unknown.DidYouMean("", "")
	case errors.As(err, &unchecked):
		return unchecked.Why
	case err != nil:
		return err.Error()
	}
	rel, _ := filepath.Rel(root, refs.File(a))
	return rel
}

// @test-link [[specification_atd_atom_reference]]
func TestWhatAReferenceMeans(t *testing.T) {
	t.Parallel()
	const none = "no workspace is loaded"
	root := tree(t, map[string]string{
		"w/.atd.workspace": `{"projects": [{"name": "a", "path": "a"}, {"name": "b", "path": "b"},
			{"name": "away", "path": "away"}, {"name": "b", "path": "b2"}, {"name": "shared", "path": "s"}]}`,
		"w/docs/x.atom.md":            "",
		"w/docs/root_only.atom.md":    "",
		"w/a/docs/x.atom.md":          "",
		"w/a/docs/mechanic_y.atom.md": "",
		"w/b/docs/x.atom.md":          "",
		"w/b/docs/b_only.atom.md":     "",
		"w/b/docs/two.atom.md":        "",
		"w/b2/docs/two.atom.md":       "",
		"w/s/docs/s_only.atom.md":     "",
		"w/new/.atd":                  "{}",
		"w/new/docs/x.atom.md":        "",
		"w/a/in/.atd":                 "{}",
		"w/a/in/docs/x.atom.md":       "",
		"alone/.atd":                  "{}",
		"alone/docs/x.atom.md":        "",
		"alone/docs/api_z.atom.md":    "",
	})
	for in, meanings := range map[string]map[string]string{
		"w/a": {
			"x": "w/a/docs/x.atom.md", "[[x]]": "w/a/docs/x.atom.md", " [[ x ]] ": "w/a/docs/x.atom.md", "a:x": "w/a/docs/x.atom.md",
			"b:x": "w/b/docs/x.atom.md", "shared:x": "w/docs/x.atom.md", "parent:x": "w/docs/x.atom.md",
			"away:x": "project 'away' is not on this machine",
			"b_only": "unknown (did you mean b:b_only?)", "root_only": "unknown (did you mean shared:root_only?)",
			"rule_mechanic_y": "unknown (did you mean mechanic_y?)", "a:rule_mechanic_y": "unknown (did you mean a:mechanic_y?)",
			"b:mechanic_y": "unknown (did you mean mechanic_y?)", "zz:x": "unknown (did you mean x?)", "zz:b_only": "unknown (did you mean b:b_only?)",
			"rule_b_only": "unknown (did you mean b:b_only?)", "nope": "unknown", "": "unknown", "b:": "unknown", "rule_": "unknown",
			// No reference can name the second b, or the one hidden by the root.
			"two": "unknown (did you mean b:two?)", "b:two": "w/b/docs/two.atom.md", "s_only": "unknown", "shared:s_only": "unknown",
		},
		"w/b2":   {"two": "w/b2/docs/two.atom.md", "b:two": "w/b/docs/two.atom.md"},
		"w/s":    {"s_only": "w/s/docs/s_only.atom.md", "shared:x": "w/docs/x.atom.md", "x": "unknown (did you mean a:x or b:x or shared:x?)"},
		"w":      {"x": "w/docs/x.atom.md", "shared:x": "w/docs/x.atom.md", "parent:root_only": "w/docs/root_only.atom.md", "a:x": "w/a/docs/x.atom.md"},
		"w/new":  {"x": "w/new/docs/x.atom.md", "a:x": "w/a/docs/x.atom.md", "new:x": "unknown (did you mean x?)", "b_only": "unknown (did you mean b:b_only?)"},
		"w/a/in": {"x": "w/a/in/docs/x.atom.md", "a:x": "w/a/docs/x.atom.md", "mechanic_y": "unknown (did you mean a:mechanic_y?)"},
		"alone":  {"x": "alone/docs/x.atom.md", "a:x": none, "shared:x": none, "rule_api_z": "unknown (did you mean api_z?)", "y": "unknown"},
	} {
		p := open(t, filepath.Join(root, in))
		refs := references(t, p)
		for ref, want := range meanings {
			a, err := refs.Written(ref, p)
			if got := meaning(root, refs, a, err); got != want {
				t.Errorf("%q in %s: %s, want %s", ref, in, got, want)
			}
		}
	}

	refs := references(t, open(t, filepath.Join(root, "w/a")))
	for typed, want := range map[string]string{
		"x": "w/a/docs/x.atom.md", "rule_mechanic_y": "w/a/docs/mechanic_y.atom.md", "[[rule_mechanic_y]]": "w/a/docs/mechanic_y.atom.md",
		"a:rule_mechanic_y": "w/a/docs/mechanic_y.atom.md", "b:user_story_b_only": "w/b/docs/b_only.atom.md",
		"b_only": "unknown (did you mean b:b_only?)", "rule_b_only": "unknown (did you mean b:b_only?)",
		"away:rule_x": "project 'away' is not on this machine", "zz:rule_x": "unknown (did you mean x?)",
	} {
		a, err := refs.Typed(typed)
		if got := meaning(root, refs, a, err); got != want {
			t.Errorf("%q typed: %s, want %s", typed, got, want)
		}
	}
}

// A reference read in another project's file means that project's atom, and is
// the same atom as the one its own name gives.
//
// @test-link [[specification_atd_atom_reference]]
func TestAnAtomIsAProjectAndAnID(t *testing.T) {
	t.Parallel()
	root := tree(t, map[string]string{
		".atd.workspace":   `{"projects": [{"name": "a", "path": "a"}, {"name": "main", "path": "."}]}`,
		"docs/x.atom.md":   "",
		"a/docs/x.atom.md": "",
		"a/docs/y.atom.md": "",
	})
	refs := references(t, open(t, root))
	must := func(ref string, in *workspace.Project) workspace.Atom {
		t.Helper()
		a, err := refs.Written(ref, in)
		if err != nil {
			t.Fatal(err)
		}
		return a
	}
	own := must("x", open(t, root))
	other := must("a:x", own.Project)
	for _, name := range []string{"main", "shared", "parent"} {
		if a := must(name+":x", other.Project); a != own || refs.File(a) != filepath.Join(root, "docs/x.atom.md") || refs.Text(a) != "x" {
			t.Errorf("%s:x is %s", name, refs.Text(a))
		}
	}
	for _, a := range []*workspace.Project{other.Project, open(t, filepath.Join(root, "a"))} {
		if must("x", a) != other || other == own || refs.Text(other) != "a:x" {
			t.Errorf("in a, x is %s, want a:x", refs.Text(must("x", a)))
		}
	}
	if _, err := refs.Written("z", other.Project); err == nil {
		t.Error("z is found")
	}
	_, err := refs.Written("y", other.Project)
	if err != nil {
		t.Error(err)
	}
	var unknown *workspace.Unknown
	if _, err = refs.Typed("y"); !errors.As(err, &unknown) || !slices.Equal(unknown.Instead, []string{"a:y"}) {
		t.Errorf("y typed at the root: %v", err)
	}
}
