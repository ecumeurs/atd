package workspace_test

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"atd-tools/config"
	"atd-tools/pkg/testutil"
	"atd-tools/pkg/workspace"
)

// tree writes files, by their paths from a new directory, and returns it.
func tree(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for rel, content := range files {
		put(t, filepath.Join(root, rel), content)
	}
	return root
}

func put(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func open(t *testing.T, dir string) *workspace.Project {
	t.Helper()
	p, err := workspace.Open(dir)
	if err != nil {
		t.Fatalf("Open(%s): %v", dir, err)
	}
	return p
}

func named(t *testing.T, dir, name string) *workspace.Project {
	t.Helper()
	p, err := workspace.OpenNamed(dir, name)
	if err != nil {
		t.Fatalf("OpenNamed(%s): %v", name, err)
	}
	return p
}

// group is a workspace listing "app", with settings of its own, and "lib",
// which has no .atd. "loose" has one and is not listed.
func group(t *testing.T) string {
	t.Helper()
	return tree(t, map[string]string{
		".atd.workspace": `{"workspace_name": "group", "projects": [
			{"name": "app", "path": "./app"}, {"name": "lib", "path": "lib", "docs_path": "specs"}, {"name": "gone", "path": "gone"}]}`,
		"app/.atd": `{"docs_path": "intent/", "max_depth": 3, "gitignore_patterns": ["zz/"],
			"supported_extensions": {".zz": true}, "orphan_excluded_types": {"RULE": true}, "hierarchical_orphan_check": false}`,
		"app/src/deep/a.go": "",
		"lib/src/l.go":      "",
		"loose/.atd":        `{}`,
		"loose/src/x.go":    "",
		"other/x.go":        "",
	})
}

// @test-link [[module_atd_projects]]
func TestOpenChoosesTheNearestProjectUpward(t *testing.T) {
	t.Parallel()
	root := group(t)
	alone := tree(t, map[string]string{"proj/.atd": `{}`, "proj/a/b/c.go": "", "none/x.go": ""})

	for _, c := range []struct {
		dir, name, root string
		workspace       bool
		fallback        bool
	}{
		{filepath.Join(root, "app"), "app", filepath.Join(root, "app"), true, false},
		{filepath.Join(root, "app/src/deep"), "app", filepath.Join(root, "app"), true, false},
		{filepath.Join(root, "lib/src"), "lib", filepath.Join(root, "lib"), true, false},
		{filepath.Join(root, "loose/src"), "", filepath.Join(root, "loose"), true, false},
		{filepath.Join(root, "other"), workspace.SharedName, root, true, true},
		{root, workspace.SharedName, root, true, true},
		{filepath.Join(alone, "proj/a/b"), "", filepath.Join(alone, "proj"), false, false},
		{filepath.Join(alone, "none"), "", filepath.Join(alone, "none"), false, true},
	} {
		p := open(t, c.dir)
		if p.Name != c.name || p.Root != c.root || (p.Workspace != nil) != c.workspace {
			t.Errorf("%s: project %q at %s, workspace %v", c.dir, p.Name, p.Root, p.Workspace != nil)
		}
		saved := config.Snapshot()
		config.Restore(p.Settings)
		if config.ProjectRoot() != c.root || config.LoadedFromFallback() != c.fallback {
			t.Errorf("%s: the settings are those of %s, fallback %v", c.dir, config.ProjectRoot(), config.LoadedFromFallback())
		}
		config.Restore(saved)
	}
}

// An entry at the workspace's own directory contains every other project: it
// must not hide them, and it gives the root its name.
func TestAListedRootHidesNoProjectBelowIt(t *testing.T) {
	t.Parallel()
	root := tree(t, map[string]string{
		".atd.workspace": `{"workspace_name": "w", "projects": [{"name": "base", "path": "."}, {"name": "api", "path": "./api"}]}`,
		"api/a.go":       "",
		"tools/t.go":     "",
	})
	if p := open(t, filepath.Join(root, "api")); p.Name != "api" {
		t.Errorf("api is in %q", p.Name)
	}
	if p := open(t, filepath.Join(root, "tools")); p.Name != "base" || p.Root != root {
		t.Errorf("tools is in %q at %s", p.Name, p.Root)
	}
}

// @test-link [[rule_atd_project_own_settings]]
func TestAListedProjectWithoutAConfigurationGetsTheDefaults(t *testing.T) {
	t.Parallel()
	root := group(t)

	for _, p := range []*workspace.Project{open(t, filepath.Join(root, "lib/src")), named(t, filepath.Join(root, "app"), "lib")} {
		if want := filepath.Join(root, "lib/specs"); p.DocsDir != want {
			t.Errorf("docs path %s, want %s", p.DocsDir, want)
		}
		want := config.Default()
		want.DocsPath = "specs"
		if want = want.Anchored(p.Root, false); !reflect.DeepEqual(p.Settings, want) {
			t.Errorf("settings %+v, want the defaults", p.Settings)
		}
	}
}

// @test-link [[rule_atd_project_own_settings]]
func TestAProjectIsReadWithItsOwnSettingsWhereverTheCommandStarts(t *testing.T) {
	saved := config.Snapshot()
	defer config.Restore(saved)
	root := group(t)
	app, lib := filepath.Join(root, "app"), filepath.Join(root, "lib")
	alone := map[string]*workspace.Project{"app": open(t, app), "lib": open(t, lib)}

	if alone["app"].Settings.MaxDepth != 3 || !alone["app"].Settings.OrphanExcludedTypes["RULE"] {
		t.Fatalf("app's settings were not read: %+v", alone["app"].Settings)
	}
	for _, start := range []string{app, lib, filepath.Join(root, "loose"), root} {
		for name, want := range alone {
			if _, err := workspace.Load(start, ""); err != nil {
				t.Fatal(err)
			}
			got, err := workspace.Load(start, name)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("from %s, -p %s is %+v, want %+v", start, name, got, want)
			}
			if !reflect.DeepEqual(config.Snapshot(), want.Settings) {
				t.Errorf("from %s, -p %s left other settings active", start, name)
			}
			if current, err := workspace.Current(); err != nil || !reflect.DeepEqual(current, want) {
				t.Errorf("from %s, -p %s: the current project is %+v, %v", start, name, current, err)
			}
		}
	}
	listed, err := alone["app"].Workspace.Listed()
	if err != nil || len(listed) != 2 || !reflect.DeepEqual(listed[0], alone["app"]) || !reflect.DeepEqual(listed[1], alone["lib"]) {
		t.Errorf("listed %+v, %v: want app and lib, the one that is not there left out", listed, err)
	}
}

// @test-link [[module_atd_projects]]
func TestANameThatCannotBeChosen(t *testing.T) {
	t.Parallel()
	root := group(t)
	for name, want := range map[string]string{"zz": "not found", "gone": filepath.Join(root, "gone")} {
		if _, err := workspace.OpenNamed(root, name); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", name, err, want)
		}
	}
	if _, err := workspace.OpenNamed(t.TempDir(), "app"); !errors.Is(err, workspace.ErrNoWorkspace) {
		t.Errorf("without a workspace: %v", err)
	}
}

// @test-link [[specification_atd_config]]
func TestABrokenFileIsNamed(t *testing.T) {
	t.Parallel()
	root := tree(t, map[string]string{
		"p/.atd":           `{"docs_path": `,
		"p/src/a.go":       "",
		"w/.atd.workspace": `{invalid`,
		"w/a/.atd":         `{}`,
	})
	for dir, file := range map[string]string{"p/src": "p/.atd", "w/a": "w/.atd.workspace"} {
		if _, err := workspace.Open(filepath.Join(root, dir)); err == nil || !strings.Contains(err.Error(), filepath.Join(root, file)) {
			t.Errorf("%s: %v, want %s named", dir, err, file)
		}
	}
}

func TestAnEntryMayNameAnotherConfigurationFile(t *testing.T) {
	t.Parallel()
	root := tree(t, map[string]string{
		".atd.workspace": `{"workspace_name": "w", "projects": [{"name": "a", "path": "a", "config_path": "conf/a.json"}]}`,
		"conf/a.json":    `{"docs_dir": "intent"}`,
		"a/x.go":         "",
	})
	if p := open(t, filepath.Join(root, "a")); p.DocsDir != filepath.Join(root, "a/intent") {
		t.Errorf("docs path %s", p.DocsDir)
	}
}

func TestTheFixtureWorkspace(t *testing.T) {
	t.Parallel()
	sb := testutil.Sandbox(t, "fixture_workspace")
	ws, err := workspace.LoadWorkspace(sb.Sub("zzfix_a").SrcDir)
	if err != nil || ws.Root() != sb.Root || len(ws.Projects) != 2 {
		t.Fatalf("%+v, %v", ws, err)
	}
	refs, err := workspace.NewReferences(open(t, sb.Sub("zzfix_a").Root), nil)
	if err != nil {
		t.Fatal(err)
	}
	a, err := refs.Typed("zzfix_b:api_zzfix_ws_beta")
	if want := filepath.Join(sb.Root, "zzfix_b/docs/api_zzfix_ws_beta.atom.md"); err != nil || refs.File(a) != want {
		t.Errorf("%s, %v, want %s", refs.File(a), err, want)
	}
}
