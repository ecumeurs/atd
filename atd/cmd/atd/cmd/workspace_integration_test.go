package cmd

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"atd-tools/pkg/workspace"
)

func workspaceFile(t *testing.T, root string) workspace.WorkspaceConfig {
	t.Helper()
	var ws workspace.WorkspaceConfig
	if err := json.Unmarshal([]byte(readTestFile(t, filepath.Join(root, ".atd.workspace"))), &ws); err != nil {
		t.Fatalf(".atd.workspace is not JSON: %v", err)
	}
	return ws
}

func TestWorkspaceCommandsIntegration(t *testing.T) {
	t.Parallel()
	root := t.TempDir()

	wantExit(t, atdCmd(t, root, "workspace", "init", "--name", "my-test-ws"), 0, "my-test-ws")
	if ws := workspaceFile(t, root); ws.WorkspaceName != "my-test-ws" || len(ws.Projects) != 0 {
		t.Errorf("new workspace = %+v", ws)
	}

	writeTestFile(t, root, "proj-1/.atd", `{"docs_path":"custom-docs/"}`)
	writeTestFile(t, root, "proj-1/custom-docs/mech_one.atom.md",
		"---\nid: mech_one\ntype: MECHANIC\nstatus: DRAFT\nlayer: IMPLEMENTATION\n---\n## INTENT\nOne.\n")
	wantExit(t, atdCmd(t, root, "workspace", "add", "--name", "proj-1", "--path", "./proj-1"), 0, "proj-1")
	ws := workspaceFile(t, root)
	if len(ws.Projects) != 1 || ws.Projects[0].Name != "proj-1" || ws.Projects[0].Path != "./proj-1" {
		t.Errorf("projects = %+v", ws.Projects)
	}

	wantExit(t, atdCmd(t, root, "workspace", "add", "--name", "proj-1", "--path", "./other"), 1, "already exists")
	wantExit(t, atdCmd(t, root, "workspace", "add", "--name", "proj-2"), 1, "required")
	if got := workspaceFile(t, root); len(got.Projects) != 1 || got.Projects[0].Path != "./proj-1" {
		t.Errorf("a refused add changed the workspace: %+v", got.Projects)
	}

	out := atdOK(t, root, "workspace", "list")
	wantLine(t, out, "Workspace: my-test-ws")
	wantLine(t, out, "proj-1: ./proj-1")
	wantLine(t, atdOK(t, root, "workspace", "list", "--project", "proj-1"), "proj-1", "(active)")

	// --project from the workspace root uses that project's configuration.
	var cfg struct {
		DocsPath string `json:"docs_path"`
	}
	decodeJSON(t, atdOK(t, root, "config", "list", "--project", "proj-1"), &cfg)
	if cfg.DocsPath != "custom-docs/" {
		t.Errorf("docs_path = %q", cfg.DocsPath)
	}
	var stats map[string]any
	decodeJSON(t, atdOK(t, root, "stats", "--project", "proj-1"), &stats)
	wantLine(t, atdOK(t, root, "query", "-s", "mech_one", "--project", "proj-1"), "mech_one")

	wantExit(t, atdCmd(t, t.TempDir(), "workspace", "list"), 1, "no workspace")
}

func TestWorkspaceInitNamesItselfAfterTheDirectory(t *testing.T) {
	t.Parallel()
	root := filepath.Join(t.TempDir(), "named-after-me")
	writeTestFile(t, root, ".keep", "")

	atdOK(t, root, "workspace", "init")
	if ws := workspaceFile(t, root); ws.WorkspaceName != "named-after-me" {
		t.Errorf("name = %q", ws.WorkspaceName)
	}
}

// A word that is no subcommand is refused; no word prints the help.
//
// @test-link [[specification_atd_config]]
func TestGroupCommandsRefuseAnUnknownWord(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	for group, word := range map[string]string{"config": "bloating-factor", "workspace": "remove"} {
		r := atdCmd(t, root, group, word)
		wantExit(t, r, 1, "unknown command", `"`+word+`"`, "atd "+group)
		if r.Out != "" {
			t.Errorf("atd %s %s printed on stdout:\n%s", group, word, r.Out)
		}
		wantExit(t, atdCmd(t, root, group), 0, "Available Commands:")
	}
}
