package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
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
	writeTestFile(t, root, hookRel, "#!/bin/bash\n# Installed automatically by: atd init\n")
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
