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

// The settings of the dropped model commands. A verify block whose values have
// the wrong type shows that nothing reads it any more.
//
// @test-link [[rule_atd_formats_stay_valid]]
func TestLoadAcceptsDroppedModelSettings(t *testing.T) {
	snap := Snapshot()
	defer Restore(snap)

	dir := t.TempDir()
	body := `{"docs_dir": "intent", "verify": {"command": 7, "max_parallelism": "no"}, ` +
		`"bloating_factor": {"default": 0.5, "type_overrides": {"API": 0.1}}, "diff_similarity_threshold": 0.9, ` +
		`"llm": {"providers": [{"name": "ide_agent", "type": "passthrough"}]}, "e2e_paths": ["last"]}`
	if err := os.WriteFile(filepath.Join(dir, ".atd"), []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
	if err := LoadFromDir(dir); err != nil {
		t.Fatalf("loading a .atd with the dropped settings: %v", err)
	}
	if ActiveConfig.DocsDir != "intent" || len(ActiveConfig.E2EPaths) != 1 {
		t.Errorf("DocsDir = %q, E2EPaths = %v: the file was not read whole", ActiveConfig.DocsDir, ActiveConfig.E2EPaths)
	}
}

func TestWrittenConfigHasNoDroppedKey(t *testing.T) {
	data, err := json.Marshal(Config{})
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"webui", "verify", "bloating_factor", "diff_similarity_threshold"} {
		if strings.Contains(string(data), `"`+key+`"`) {
			t.Errorf("a written .atd still holds the %s key: %s", key, data)
		}
	}
}
