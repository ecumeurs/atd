package atom

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// @test-link [[specification_atd_atom_retirement]]
func TestIsKnownStatus(t *testing.T) {
	cases := []struct {
		status string
		want   bool
	}{
		{"DRAFT", true},
		{"REVIEW", true},
		{"STABLE", true},
		{"DEPRECATED", true},
		{" deprecated ", true},
		{"ARCHIVED", false},
		{"OBSOLETE", false},
		{"", false},
	}
	for _, tc := range cases {
		if got := IsKnownStatus(tc.status); got != tc.want {
			t.Errorf("IsKnownStatus(%q) = %v, want %v", tc.status, got, tc.want)
		}
	}
}

// @test-link [[specification_atd_atom_retirement]]
func TestResolveSuccessor(t *testing.T) {
	atoms := map[string][2]string{ // id -> {status, superseded_by}
		"live":      {"STABLE", ""},
		"dep_live":  {"DEPRECATED", "live"},
		"dep_chain": {"DEPRECATED", "[[dep_live]]"},
		"dep_end":   {"DEPRECATED", ""},
		"dep_ghost": {"DEPRECATED", "ghost"},
		"cyc_a":     {"DEPRECATED", "cyc_b"},
		"cyc_b":     {"DEPRECATED", "cyc_a"},
		"dep_xproj": {"DEPRECATED", "other:rule_c"},
		"rule_c":    {"DEPRECATED", ""},
	}
	lookup := func(id string) (string, string, bool) {
		a, ok := atoms[id]
		return a[0], a[1], ok
	}
	cases := []struct {
		start   string
		want    string
		wantErr string
	}{
		{"live", "live", ""},
		{"dep_live", "live", ""},
		{"dep_chain", "live", ""},
		{"dep_end", "", "names no successor"},
		{"dep_ghost", "", "missing atom: [[ghost]]"},
		{"ghost", "", "missing atom: [[ghost]]"},
		{"cyc_a", "", "cycle"},
		{"dep_xproj", "other:rule_c", ""},
		{"[[other:rule_x]]", "other:rule_x", ""},
	}
	for _, tc := range cases {
		got, err := ResolveSuccessor(tc.start, lookup)
		if tc.wantErr != "" {
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("ResolveSuccessor(%q) err = %v, want containing %q", tc.start, err, tc.wantErr)
			}
			continue
		}
		if err != nil || got != tc.want {
			t.Errorf("ResolveSuccessor(%q) = %q, %v; want %q", tc.start, got, err, tc.want)
		}
	}
}

// @test-link [[specification_atd_atom_retirement]]
func TestParseSupersededBy(t *testing.T) {
	cases := []struct {
		line string
		want string
	}{
		{"superseded_by: [[rule_new]]", "rule_new"},
		{"superseded_by: rule_new", "rule_new"},
		{`superseded_by: "[[rule_new]]"`, "rule_new"},
		{"", ""},
	}
	for _, tc := range cases {
		path := filepath.Join(t.TempDir(), "rule_old.atom.md")
		content := "---\nid: rule_old\nstatus: DEPRECATED\n" + tc.line + "\nparents: []\n---\n\n# Old\n\n## INTENT\nx\n"
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
		a, err := Parse(path)
		if err != nil {
			t.Fatal(err)
		}
		if a.SupersededBy != tc.want {
			t.Errorf("line %q: SupersededBy = %q, want %q", tc.line, a.SupersededBy, tc.want)
		}
		if !FileIsDeprecated(path) {
			t.Errorf("FileIsDeprecated(%s) = false, want true", path)
		}
	}
}

// @test-link [[specification_atd_atom_retirement]]
func TestUpdateRejectsUnknownStatus(t *testing.T) {
	cases := []struct {
		status  string
		wantErr bool
	}{
		{"DEPRECATED", false},
		{"REVIEW", false},
		{"ARCHIVED", true},
		{"bogus", true},
	}
	for _, tc := range cases {
		path := writeAtomFile(t, "req_status_test", "DRAFT", "ARCHITECTURE")
		_, err := Update(UpdateOptions{FilePath: path, SetArgs: []string{"status=" + tc.status}})
		if tc.wantErr != (err != nil) {
			t.Errorf("status=%s: err = %v, wantErr %v", tc.status, err, tc.wantErr)
		}
		if err != nil && !strings.Contains(err.Error(), "invalid status") {
			t.Errorf("status=%s: unexpected error %v", tc.status, err)
		}
	}
}
