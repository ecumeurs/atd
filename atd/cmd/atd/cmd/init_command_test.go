package cmd

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"atd-tools/pkg/atom"
)

const (
	starterAtom = "req_tech_debt_backlog.atom.md"
	hookRel     = ".git/hooks/pre-commit"
)

func docsPathOf(t *testing.T, root string) string {
	t.Helper()
	var cfg struct {
		DocsPath string `json:"docs_path"`
	}
	if err := json.Unmarshal([]byte(readTestFile(t, filepath.Join(root, ".atd"))), &cfg); err != nil {
		t.Fatalf(".atd is not JSON: %v", err)
	}
	return cfg.DocsPath
}

func gitDir(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	runGit(t, root, "init", "-q")
	return root
}

func wantStarterAtom(t *testing.T, docs string) {
	t.Helper()
	a, err := atom.Parse(filepath.Join(docs, starterAtom))
	if err != nil {
		t.Fatalf("the starting atom: %v", err)
	}
	if a.ID != "req_tech_debt_backlog" || a.Layer != "BUSINESS" {
		t.Errorf("starting atom = %s in layer %s", a.ID, a.Layer)
	}
}

// wantHook checks that the hook is there, can run, and calls the link check.
func wantHook(t *testing.T, root string) {
	t.Helper()
	path := filepath.Join(root, hookRel)
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("no pre-commit hook: %v", err)
	}
	if info.Mode()&0o111 == 0 {
		t.Errorf("the hook is not executable: %v", info.Mode())
	}
	if !strings.Contains(readTestFile(t, path), "atd links --staged") {
		t.Error("the hook does not run the link check")
	}
}

// @test-link [[service_atd_init]]
func TestInitWritesTheProjectThenRefuses(t *testing.T) {
	t.Parallel()
	root := gitDir(t)

	wantExit(t, atdCmd(t, root, "init"), 0, "Initialized ATD project.")
	if got := docsPathOf(t, root); got != "docs/" {
		t.Errorf("docs_path = %q", got)
	}
	wantStarterAtom(t, filepath.Join(root, "docs"))
	wantHook(t, root)

	writeTestFile(t, root, ".atd", `{"docs_path":"kept/"}`)
	wantExit(t, atdCmd(t, root, "init"), 1, "already exists", "--force", "--upgrade")
	if got := docsPathOf(t, root); got != "kept/" {
		t.Errorf("a refused init rewrote .atd: docs_path = %q", got)
	}

	wantExit(t, atdCmd(t, root, "init", "--force"), 0)
	if got := docsPathOf(t, root); got != "docs/" {
		t.Errorf("--force did not overwrite .atd: docs_path = %q", got)
	}
}

// @test-link [[service_atd_init]]
func TestInitUpgradeKeepsTheConfiguration(t *testing.T) {
	t.Parallel()
	root := gitDir(t)
	const config = `{"docs_path":"specs/"}`
	writeTestFile(t, root, ".atd", config)
	writeTestFile(t, root, hookRel, "#!/bin/bash\n# ATD Structural Integrity Check\n")
	if err := os.Chmod(filepath.Join(root, hookRel), 0o755); err != nil {
		t.Fatal(err)
	}

	wantExit(t, atdCmd(t, root, "init", "--upgrade"), 0, "upgrade")
	if got := readTestFile(t, filepath.Join(root, ".atd")); got != config {
		t.Errorf("--upgrade changed .atd: %s", got)
	}
	wantHook(t, root)
	wantStarterAtom(t, filepath.Join(root, "specs"))

	// The atom that is there is left as it is.
	editTestFile(t, root, "specs/"+starterAtom, "## INTENT\n", "## INTENT\nOurs.\n")
	before := readTestFile(t, filepath.Join(root, "specs", starterAtom))
	wantExit(t, atdCmd(t, root, "init", "--upgrade"), 0, "already exists")
	if got := readTestFile(t, filepath.Join(root, "specs", starterAtom)); got != before {
		t.Error("--upgrade rewrote the existing starting atom")
	}
}

// @test-link [[service_atd_init]]
func TestInitDirAndDocsFlags(t *testing.T) {
	t.Parallel()
	root := gitDir(t)

	wantExit(t, atdCmd(t, t.TempDir(), "init", "--dir", root, "--docs", "specs/"), 0)
	if got := docsPathOf(t, root); got != "specs/" {
		t.Errorf("docs_path = %q", got)
	}
	wantStarterAtom(t, filepath.Join(root, "specs"))
}

// @test-link [[service_atd_init]]
func TestInitWithoutAHooksDirectory(t *testing.T) {
	t.Parallel()

	t.Run("not_a_repository", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		wantExit(t, atdCmd(t, root, "init"), 0, "Hook:    SKIPPED")
		wantStarterAtom(t, filepath.Join(root, "docs"))
	})

	t.Run("git_worktree", func(t *testing.T) {
		t.Parallel()
		main := gitDir(t)
		runGit(t, main, "commit", "-q", "--allow-empty", "-m", "base")
		linked := filepath.Join(t.TempDir(), "linked")
		runGit(t, main, "worktree", "add", "-q", linked)

		wantExit(t, atdCmd(t, linked, "init"), 0, "Hook:    SKIPPED")
		wantStarterAtom(t, filepath.Join(linked, "docs"))
	})
}

const foreignHook = "#!/bin/sh\necho ours\n"

// preCommitFiles is every file of the hooks directory that git's samples did
// not put there, by name.
func preCommitFiles(t *testing.T, root string) map[string]string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(root, ".git", "hooks", "pre-commit*"))
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]string{}
	for _, f := range files {
		if !strings.HasSuffix(f, ".sample") {
			found[filepath.Base(f)] = readTestFile(t, f)
		}
	}
	return found
}

// @test-link [[service_atd_init]]
func TestInitKeepsAHookItDidNotWrite(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{{"init"}, {"init", "--upgrade"}, {"init", "--force"}} {
		t.Run(strings.Join(args, "_"), func(t *testing.T) {
			t.Parallel()
			root := gitDir(t)
			writeTestFile(t, root, hookRel, foreignHook)
			saved := filepath.Join(root, hookRel+".saved")

			wantExit(t, atdCmd(t, root, args...), 0, saved)
			wantHook(t, root)
			want := map[string]string{"pre-commit": preCommitHookContent, "pre-commit.saved": foreignHook}
			if got := preCommitFiles(t, root); !maps.Equal(got, want) {
				t.Errorf("hooks = %q", got)
			}
		})
	}
}

// @test-link [[service_atd_init]]
func TestInitNeverOverwritesASavedHook(t *testing.T) {
	t.Parallel()
	root := gitDir(t)
	writeTestFile(t, root, hookRel, foreignHook)
	atdOK(t, root, "init")

	// atd's own hook is not saved as if it were someone else's.
	if r := atdCmd(t, root, "init", "--upgrade"); r.Code != 0 || strings.Contains(r.All(), ".saved") {
		t.Errorf("second --upgrade: exit %d\n%s", r.Code, r.All())
	}
	if got := preCommitFiles(t, root); len(got) != 2 {
		t.Errorf("hooks after a second --upgrade = %q", got)
	}

	const another = "#!/bin/sh\necho another\n"
	writeTestFile(t, root, hookRel, another)
	wantExit(t, atdCmd(t, root, "init", "--upgrade"), 0, "pre-commit.saved.1")
	want := map[string]string{"pre-commit": preCommitHookContent, "pre-commit.saved": foreignHook, "pre-commit.saved.1": another}
	if got := preCommitFiles(t, root); !maps.Equal(got, want) {
		t.Errorf("hooks = %q", got)
	}
}

// @test-link [[service_atd_init]]
func TestInitKnowsItsOlderHooksByTheirHeader(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		hook string
		ours bool
	}{
		"older":           {"#!/bin/bash\n# ATD Structural Integrity Check\nexit 0\n", true},
		"older_crlf":      {"#!/bin/bash\r\n# ATD Structural Integrity Check\r\nexit 0\r\n", true},
		"mentions_it":     {"#!/bin/bash\n# runs after the\n# ATD Structural Integrity Check\n", false},
		"empty":           {"", false},
		"wraps_atds_hook": {"#!/bin/bash\n./lint.sh\n# ATD Structural Integrity Check\n", false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			root := gitDir(t)
			writeTestFile(t, root, hookRel, c.hook)
			atdOK(t, root, "init", "--upgrade")
			wantHook(t, root)
			if saved := len(preCommitFiles(t, root)) == 2; saved == c.ours {
				t.Errorf("saved = %v for a hook that is ours = %v", saved, c.ours)
			}
		})
	}
}

// @test-link [[service_atd_init]]
func TestInitUpgradeMakesTheHookExecutable(t *testing.T) {
	t.Parallel()
	for _, mode := range []os.FileMode{0o644, 0o444, 0o600} {
		for name, hook := range map[string]string{"ours": preCommitHookContent, "foreign": foreignHook} {
			t.Run(fmt.Sprintf("%s_%o", name, mode), func(t *testing.T) {
				t.Parallel()
				root := gitDir(t)
				writeTestFile(t, root, hookRel, hook)
				if err := os.Chmod(filepath.Join(root, hookRel), mode); err != nil {
					t.Fatal(err)
				}
				atdOK(t, root, "init", "--upgrade")
				wantHook(t, root)
			})
		}
	}
}

// A hook that is a link to a file of the project stays one, and that file is
// not written to.
//
// @test-link [[service_atd_init]]
func TestInitKeepsALinkedHook(t *testing.T) {
	t.Parallel()
	root := gitDir(t)
	writeTestFile(t, root, "scripts/hook.sh", foreignHook)
	if err := os.Symlink("../../scripts/hook.sh", filepath.Join(root, hookRel)); err != nil {
		t.Fatal(err)
	}

	atdOK(t, root, "init")

	wantHook(t, root)
	if got := readTestFile(t, filepath.Join(root, "scripts/hook.sh")); got != foreignHook {
		t.Errorf("the linked script was rewritten:\n%s", got)
	}
	if target, err := os.Readlink(filepath.Join(root, hookRel+".saved")); err != nil || target != "../../scripts/hook.sh" {
		t.Errorf("saved link = %q, %v", target, err)
	}
}

// The starting atom sends its reader to commands that answer.
//
// @test-link [[service_atd_init]]
func TestInitStartingAtomRecommendsWhatAtdCanAnswer(t *testing.T) {
	t.Parallel()
	root := gitDir(t)
	atdOK(t, root, "init")
	starter := readTestFile(t, filepath.Join(root, "docs", starterAtom))
	if strings.Contains(starter, "parents: [[") || strings.Contains(starter, "atd query") {
		t.Errorf("the starting atom still recommends the query:\n%s", starter)
	}
	for _, command := range []string{"`atd weave`", "`atd trace req_tech_debt_backlog`"} {
		if !strings.Contains(starter, command) {
			t.Errorf("the starting atom does not name %s", command)
		}
	}

	writeTestFile(t, root, "docs/mech_child.atom.md",
		"---\nid: mech_child\ntype: MECHANIC\nstatus: DRAFT\nlayer: IMPLEMENTATION\nparents:\n  - [[req_tech_debt_backlog]]\ndependents: []\n---\n")
	atdOK(t, root, "weave")
	var snap struct {
		Slice struct {
			Dependents []string `json:"dependents"`
		} `json:"graph_slice"`
	}
	decodeJSON(t, atdOK(t, root, "trace", "req_tech_debt_backlog"), &snap)
	if !slices.Equal(snap.Slice.Dependents, []string{"mech_child"}) {
		t.Errorf("dependents = %q", snap.Slice.Dependents)
	}
}

// A new .atd holds nothing for the parts that are gone.
//
// @test-link [[service_atd_init]]
func TestInitWritesNoSettingOfARemovedPart(t *testing.T) {
	t.Parallel()
	root := gitDir(t)
	atdOK(t, root, "init")

	var cfg struct {
		LLM struct {
			Providers []struct{ Type string }
			Models    map[string]struct{ Tasks []string }
		}
	}
	text := readTestFile(t, filepath.Join(root, ".atd"))
	decodeJSON(t, text, &cfg)
	for _, key := range []string{"webui", "verify", "diff_similarity_threshold", "bloating_factor"} {
		if strings.Contains(text, `"`+key+`"`) {
			t.Errorf("a new .atd holds %s:\n%s", key, text)
		}
	}
	if len(cfg.LLM.Providers) == 0 || len(cfg.LLM.Models) == 0 {
		t.Fatalf("no provider or no model:\n%s", text)
	}
	for _, p := range cfg.LLM.Providers {
		if p.Type == "passthrough" {
			t.Errorf("a new .atd holds a passthrough provider:\n%s", text)
		}
	}
	for name, m := range cfg.LLM.Models {
		if slices.Contains(m.Tasks, "text_generation") {
			t.Errorf("model %s has the task text_generation", name)
		}
	}
}
