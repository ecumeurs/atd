package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// @test-link [[rule_atd_formats_stay_valid]]
func TestLoadAcceptsWebUIBlock(t *testing.T) {
	snap := Snapshot()
	defer Restore(snap)

	dir := t.TempDir()
	body := `{"docs_dir": "intent", "webui": {"host": "127.0.0.1", "port": 9000, "toolkit_path": "x"}}`
	if err := os.WriteFile(filepath.Join(dir, ".atd"), []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
	if err := LoadFromDir(dir); err != nil {
		t.Fatalf("loading a .atd with a webui block: %v", err)
	}
	if ActiveConfig.DocsDir != "intent" {
		t.Errorf("DocsDir = %q, want \"intent\": the file was not read", ActiveConfig.DocsDir)
	}
}

func TestWrittenConfigHasNoWebUIKey(t *testing.T) {
	data, err := json.Marshal(Config{})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), `"webui"`) {
		t.Errorf("a written .atd still holds a webui key: %s", data)
	}
}
