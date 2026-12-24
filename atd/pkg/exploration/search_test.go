package exploration

import (
	"os"
	"path/filepath"
	"testing"

	"atd-tools/config"
)

// @test-link [[specification_atd_atom_retirement]]
func TestGrepSearchSkipsDeprecatedAtoms(t *testing.T) {
	dir := t.TempDir()
	for id, status := range map[string]string{"rule_live": "STABLE", "rule_old": "DEPRECATED"} {
		content := "---\nid: " + id + "\nstatus: " + status + "\nparents: []\n---\n\n# " + id + "\n\n## INTENT\nzzdepkw\n"
		if err := os.WriteFile(filepath.Join(dir, id+".atom.md"), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	cfg := config.Snapshot()
	results, err := GrepSearchWithConfig("zzdepkw", dir, "", &cfg)
	if err != nil {
		t.Fatalf("GrepSearch: %v", err)
	}
	if len(results) != 1 || results[0].FilePath != "rule_live.atom.md" {
		t.Errorf("expected only rule_live.atom.md, got %+v", results)
	}
}
