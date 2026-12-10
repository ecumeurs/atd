package exploration

import (
	"os"
	"path/filepath"
	"testing"

	"atd-tools/config"
	"atd-tools/pkg/store"
	"atd-tools/pkg/testutil/fakeprovider"
)

// writeStatusAtom writes a minimal atom carrying the keyword zzdepkw.
func writeStatusAtom(t *testing.T, dir, id, status string) string {
	t.Helper()
	path := filepath.Join(dir, id+".atom.md")
	content := "---\nid: " + id + "\nstatus: " + status + "\nparents: []\n---\n\n# " + id + "\n\n## INTENT\nzzdepkw\n"
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

// @test-link [[specification_atd_atom_retirement]]
func TestSearchSkipsDeprecatedAtoms(t *testing.T) {
	dir := t.TempDir()
	live := writeStatusAtom(t, dir, "rule_live", "STABLE")
	old := writeStatusAtom(t, dir, "rule_old", "DEPRECATED")

	t.Run("semantic", func(t *testing.T) {
		fake := fakeprovider.InstallOllama(t)
		fake.SetEmbedTable(map[string][]float32{"zzdep query": {1, 0, 0}})
		dbPath := filepath.Join(t.TempDir(), "index.db")
		seedIndex(t, dbPath, []store.IndexEntry{
			{ChunkID: "old", Content: "old", Embedding: []float32{1, 0, 0}, AtomPath: old},
			{ChunkID: "live", Content: "live", Embedding: []float32{0.9, 0.1, 0}, AtomPath: live},
		})
		results, err := SemanticSearch("zzdep query", dbPath, 1, "all", "")
		if err != nil {
			t.Fatalf("SemanticSearch: %v", err)
		}
		if len(results) != 1 || results[0].FilePath != live {
			t.Errorf("expected only the live atom within limit=1, got %+v", results)
		}
	})

	t.Run("grep", func(t *testing.T) {
		cfg := config.Snapshot()
		results, err := GrepSearchWithConfig("zzdepkw", dir, "", &cfg)
		if err != nil {
			t.Fatalf("GrepSearch: %v", err)
		}
		if len(results) != 1 || results[0].FilePath != "rule_live.atom.md" {
			t.Errorf("expected only rule_live.atom.md, got %+v", results)
		}
	})
}
