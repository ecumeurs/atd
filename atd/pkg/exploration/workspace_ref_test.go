package exploration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// @test-link [[specification_atd_atom_reference]]
func TestResolveAtom(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "atd-workspace-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	// Create workspace structure
	projA := filepath.Join(tmpDir, "project-a")
	projB := filepath.Join(tmpDir, "project-b")
	os.MkdirAll(filepath.Join(projA, "docs"), 0755)
	os.MkdirAll(filepath.Join(projB, "docs"), 0755)

	atomA := `---
id: atom-a
human_name: "Atom A"
---
`
	os.WriteFile(filepath.Join(projA, "docs", "atom-a.atom.md"), []byte(atomA), 0644)

	wsConfig := `{
		"workspace_name": "test-ws",
		"projects": [
			{"name": "project-a", "path": "./project-a"},
			{"name": "project-b", "path": "./project-b"}
		]
	}`
	os.WriteFile(filepath.Join(tmpDir, ".atd.workspace"), []byte(wsConfig), 0644)

	explorer := loadExplorer(t, projB)

	// A plain ID is never another project's atom.
	_, err = explorer.ResolveAtom("atom-a")
	if err == nil || !strings.Contains(err.Error(), "did you mean 'project-a:atom-a'?") {
		t.Errorf("expected a plain ID that only project-a has to be unknown, with the reference to write, got: %v", err)
	}

	// Test cross-project resolution
	node, err := explorer.ResolveAtom("project-a:atom-a")
	if err != nil {
		t.Fatalf("failed to resolve project-a:atom-a: %v", err)
	}
	if node.ID != "atom-a" {
		t.Errorf("expected atom-a, got %s", node.ID)
	}

	// Test non-existent project
	_, err = explorer.ResolveAtom("project-c:atom-c")
	if err == nil || !strings.Contains(err.Error(), "lists no project 'project-c'") {
		t.Errorf("expected an error naming the project that is not listed, got: %v", err)
	}
}
