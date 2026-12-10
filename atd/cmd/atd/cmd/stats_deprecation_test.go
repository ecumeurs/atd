package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"atd-tools/config"
)

// @test-link [[specification_atd_atom_retirement]]
// @test-link [[service_atd_stats]]
func TestStatsCountsDeprecatedSeparately(t *testing.T) {
	dir := writeAtoms(t, map[string]string{
		"rule_live.atom.md": retirementAtomSource("rule_live", "STABLE", "", "[]"),
		"rule_old.atom.md":  retirementAtomSource("rule_old", "DEPRECATED", "rule_live", "[]"),
		"impl.go":           "package x\n\n// @spec-link [[rule_old]]\nfunc F() {}\n",
	})
	if err := os.WriteFile(filepath.Join(dir, ".atd"), []byte(`{"version": 1}`), 0644); err != nil {
		t.Fatal(err)
	}
	saved := config.Snapshot()
	defer config.Restore(saved)
	config.LoadFromDir(dir)

	out, err := runStats(dir, dir, false)
	if err != nil {
		t.Fatal(err)
	}
	var r StatsReport
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatal(err)
	}
	if r.TotalAtoms != 1 || r.DeprecatedAtoms != 1 {
		t.Errorf("total=%d deprecated=%d, want 1 and 1", r.TotalAtoms, r.DeprecatedAtoms)
	}
	if r.ByStatus["DEPRECATED"] != 0 || r.ByType["RULE"] != 1 || r.ImplementedTotalCount != 0 {
		t.Errorf("DEPRECATED atom leaked into other figures: %s", out)
	}
}
