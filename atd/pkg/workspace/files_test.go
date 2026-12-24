package workspace_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"atd-tools/config"
	"atd-tools/pkg/workspace"
)

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@localhost",
		"-c", "protocol.file.allow=always"}, args...)...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func wantFiles(t *testing.T, p *workspace.Project, want ...string) {
	t.Helper()
	got, err := p.Files()
	if err != nil {
		t.Fatalf("Files: %v", err)
	}
	if !slices.Equal(got, want) {
		t.Errorf("files of %s:\n got %q\nwant %q", p.Root, got, want)
	}
}

// wantAtoms compares the atom files, by their paths from the project's root.
func wantAtoms(t *testing.T, p *workspace.Project, want ...string) {
	t.Helper()
	atoms, err := p.Atoms()
	if err != nil {
		t.Fatalf("Atoms: %v", err)
	}
	var got []string
	for _, a := range atoms {
		rel, err := filepath.Rel(p.Root, a.Path)
		if err != nil || a.ID+workspace.AtomSuffix != filepath.Base(rel) {
			t.Errorf("atom %+v: %v", a, err)
		}
		got = append(got, rel)
	}
	if !slices.Equal(got, want) {
		t.Errorf("atoms of %s:\n got %q\nwant %q", p.Root, got, want)
	}
}

// @test-link [[module_atd_projects]]
func TestFilesAreThoseGitDoesNotIgnore(t *testing.T) {
	t.Parallel()
	root := tree(t, map[string]string{
		".atd":                 `{"gitignore_patterns": ["generated/", "/top.go"]}`,
		".gitignore":           "*.log\nout/*\n!out/kept.go\nbuild/\n",
		"rebuild/r.go":         "",
		"build/tracked.go":     "",
		"dist/d.go":            "",
		"out/kept.go":          "",
		"out/dropped.go":       "",
		"sub/.gitignore":       "private.go\n",
		"sub/private.go":       "",
		"sub/private_test.go":  "",
		"sub/top.go":           "",
		"sub-other/s.go":       "",
		"top.go":               "",
		"generated/g.go":       "",
		"x.log":                "",
		"deleted.go":           "",
		"untracked, é.go":      "",
		".github/workflow.yml": "",
	})
	git(t, root, "init", "-q")
	git(t, root, "add", ".atd", "rebuild", "dist", "deleted.go", "sub-other", ".gitignore")
	git(t, root, "add", "-f", "build/tracked.go")
	git(t, root, "commit", "-qm", "x")
	if err := os.Remove(filepath.Join(root, "deleted.go")); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(root, "build/untracked.go"), "")

	wantFiles(t, open(t, root),
		".atd", ".github/workflow.yml", ".gitignore", "build/tracked.go", "dist/d.go", "out/kept.go", "rebuild/r.go",
		"sub/.gitignore", "sub/private_test.go", "sub/top.go", "sub-other/s.go", "untracked, é.go")
}

// Outside a repository: the walk, with its exclusions as they are.
func TestFilesOutsideGit(t *testing.T) {
	t.Parallel()
	files := map[string]string{
		".gitignore":          "*.log\n!kept.log\nprivate/\n",
		"src/keep.go":         "",
		"src/kept.log":        "",
		"private/p.go":        "",
		"vendor/skip.go":      "",
		"node_modules/s.go":   "",
		"dist/skip.go":        "",
		"build/skip.go":       "",
		"rebuild/skip.go":     "",
		"target/skip.go":      "",
		"sub/.hidden/skip.go": "",
		".hidden/skip.go":     "",
		"sub/.gitignore":      "nested.go\n",
		"sub/nested.go":       "",
	}
	wantFiles(t, open(t, tree(t, files)), "src/keep.go", "sub/nested.go")

	// A project's own patterns replace the usual ones, target/ among them.
	files[".atd"] = `{"gitignore_patterns": ["src/"]}`
	wantFiles(t, open(t, tree(t, files)), "sub/nested.go", "target/skip.go")
}

// A hook sets git's variables for the project being committed.
//
// @test-link [[module_atd_projects]]
func TestFilesOfAProjectWhateverGitIsToldOfAnother(t *testing.T) {
	root := tree(t, map[string]string{"a/a.go": "", "a/skip.log": "", "a/.gitignore": "*.log\n", "b/b.go": ""})
	a, b := filepath.Join(root, "a"), filepath.Join(root, "b")
	git(t, a, "init", "-q")
	git(t, b, "init", "-q")
	git(t, b, "add", ".")
	t.Setenv("GIT_DIR", filepath.Join(b, ".git"))
	t.Setenv("GIT_WORK_TREE", b)
	t.Setenv("GIT_INDEX_FILE", filepath.Join(b, ".git/index"))
	t.Setenv("GIT_PREFIX", "zz/")

	wantFiles(t, open(t, a), ".gitignore", "a.go")
}

// @test-link [[rule_atd_file_has_one_project]]
func TestAFileBelongsToTheNearestProjectAlone(t *testing.T) {
	t.Parallel()
	files := map[string]string{
		".atd.workspace":           `{"workspace_name": "w", "projects": [{"name": "listed", "path": "libs/listed"}]}`,
		".atd":                     `{}`,
		".gitignore":               ".atd\n",
		"a.go":                     "",
		"docs/rule_a.atom.md":      "",
		"docs/in/.atd":             `{}`,
		"docs/in/rule_in.atom.md":  "",
		"libs/listed/l.go":         "",
		"libs/listed/sub/.atd":     `{}`,
		"libs/listed/sub/deep/s.c": "",
		"libs/near.go":             "",
		"nested/.atd":              `{}`,
		"nested/docs/r.atom.md":    "",
		"nested/src/n.go":          "",
	}
	for _, inGit := range []bool{true, false} {
		root := tree(t, files)
		var hidden []string
		if inGit {
			git(t, root, "init", "-q")
			hidden = []string{".atd.workspace", ".gitignore"}
		}
		outer := open(t, root)
		wantFiles(t, outer, append(hidden, "a.go", "docs/rule_a.atom.md", "libs/near.go")...)
		wantAtoms(t, outer, "docs/rule_a.atom.md")
		wantFiles(t, open(t, filepath.Join(root, "libs/listed")), "l.go")
		wantFiles(t, open(t, filepath.Join(root, "libs/listed/sub")), "deep/s.c")
		nested := open(t, filepath.Join(root, "nested/src"))
		wantFiles(t, nested, "docs/r.atom.md", "src/n.go")
		wantAtoms(t, nested, "docs/r.atom.md")
	}
}

func TestASubmoduleIsNotPartOfTheProjectAroundIt(t *testing.T) {
	t.Parallel()
	root := tree(t, map[string]string{"lib/l.go": "", "app/a.go": "", "app/clone/.keep": ""})
	lib, app := filepath.Join(root, "lib"), filepath.Join(root, "app")
	git(t, lib, "init", "-q")
	git(t, lib, "add", ".")
	git(t, lib, "commit", "-qm", "x")
	git(t, app, "init", "-q")
	git(t, app, "submodule", "add", "-q", lib, "module")
	git(t, filepath.Join(app, "clone"), "init", "-q")

	wantFiles(t, open(t, app), ".gitmodules", "a.go")
}

// @test-link [[rule_atd_atoms_are_those_under_docs_path]]
func TestAtomsAreThoseUnderTheDocsPath(t *testing.T) {
	t.Parallel()
	root := tree(t, map[string]string{
		".atd":                          `{"docs_path": "intent"}`,
		"intent/rule_a.atom.md":         "",
		"intent/deep/er/rule_b.atom.md": "",
		"intent/notes.md":               "",
		"intent/rule_skip.atom.md":      "",
		".gitignore":                    "rule_skip*\n",
		"testdata/docs/rule_a.atom.md":  "",
		"docs/rule_c.atom.md":           "",
	})
	want := []string{"intent/deep/er/rule_b.atom.md", "intent/rule_a.atom.md"}
	wantAtoms(t, open(t, root), want...)
	git(t, root, "init", "-q")
	wantAtoms(t, open(t, root), want...)

	chosen, err := workspace.With(root, "testdata/docs", config.Default())
	if err != nil {
		t.Fatal(err)
	}
	wantAtoms(t, chosen, "testdata/docs/rule_a.atom.md")
	wantAtoms(t, open(t, t.TempDir()))
}

func TestADocsPathThatIsAnotherProject(t *testing.T) {
	t.Parallel()
	root := tree(t, map[string]string{".atd": `{}`, "docs/.atd": `{"docs_path": "."}`, "docs/rule_a.atom.md": ""})
	wantAtoms(t, open(t, root))
	wantAtoms(t, open(t, filepath.Join(root, "docs")), "rule_a.atom.md")
}

// @test-link [[module_atd_projects]]
func TestTwoFilesWithOneIDAreTwoAtoms(t *testing.T) {
	t.Parallel()
	root := tree(t, map[string]string{".atd": `{}`, "docs/rule_a.atom.md": "", "docs/old/rule_a.atom.md": ""})
	wantAtoms(t, open(t, root), "docs/old/rule_a.atom.md", "docs/rule_a.atom.md")
}
