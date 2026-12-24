package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"atd-tools/config"
)

// retirementAtomSource renders an ARCHITECTURE RULE atom with the given
// status, optional superseded_by and parents block.
func retirementAtomSource(id, status, supersededBy, parents string) string {
	sup := ""
	if supersededBy != "" {
		sup = "superseded_by: [[" + supersededBy + "]]\n"
	}
	return `---
id: ` + id + `
human_name: "` + id + `"
type: RULE
layer: ARCHITECTURE
version: 1.0
status: ` + status + `
` + sup + `priority: 3
tags: []
parents: ` + parents + `
dependents: []
---

# ` + id + `

## INTENT
intent

## THE RULE / LOGIC
logic

## TECHNICAL INTERFACE (The Bridge)
bridge

## EXPECTATION
expectation
`
}

// lintProject writes files under a fresh project root and runs lint on it.
func lintProject(t *testing.T, files map[string]string) (string, error) {
	t.Helper()
	return lintDir(t, writeAtoms(t, files))
}

// lintDir makes dir a project whose docs path is dir itself, and lints it.
func lintDir(t *testing.T, dir string) (string, error) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, ".atd"), []byte(`{"docs_path": "."}`), 0644); err != nil {
		t.Fatal(err)
	}
	saved := config.Snapshot()
	defer config.Restore(saved)
	if err := config.LoadFromDir(dir); err != nil {
		t.Fatal(err)
	}
	return runLint(dir)
}

// @test-link [[specification_atd_atom_retirement]]
// @test-link [[service_atd_lint]]
func TestLintStatusAndSupersession(t *testing.T) {
	cases := []struct {
		name     string
		files    map[string]string
		wantErr  bool
		expected []string
		absent   []string
	}{
		{
			name:     "unknown status rejected",
			files:    map[string]string{"rule_a.atom.md": retirementAtomSource("rule_a", "OBSOLETE", "", "[]")},
			wantErr:  true,
			expected: []string{"Invalid status enum: OBSOLETE"},
		},
		{
			name:    "lower-case known status accepted",
			files:   map[string]string{"rule_a.atom.md": retirementAtomSource("rule_a", "deprecated", "", "[]")},
			wantErr: false,
			absent:  []string{"Invalid status enum"},
		},
		{
			name:     "superseded_by names a missing atom",
			files:    map[string]string{"rule_a.atom.md": retirementAtomSource("rule_a", "DEPRECATED", "rule_ghost", "[]")},
			wantErr:  true,
			expected: []string{"superseded_by names a missing atom: [[rule_ghost]]"},
		},
		{
			name:     "superseded_by names the atom itself",
			files:    map[string]string{"rule_a.atom.md": retirementAtomSource("rule_a", "DEPRECATED", "rule_a", "[]")},
			wantErr:  true,
			expected: []string{"superseded_by names the atom itself"},
		},
		{
			name: "superseded_by cycle",
			files: map[string]string{
				"rule_a.atom.md": retirementAtomSource("rule_a", "DEPRECATED", "rule_b", "[]"),
				"rule_b.atom.md": retirementAtomSource("rule_b", "DEPRECATED", "rule_a", "[]"),
			},
			wantErr:  true,
			expected: []string{"superseded_by cycle"},
		},
		{
			name: "chain ends at a DEPRECATED atom with no successor",
			files: map[string]string{
				"rule_a.atom.md": retirementAtomSource("rule_a", "DEPRECATED", "rule_b", "[]"),
				"rule_b.atom.md": retirementAtomSource("rule_b", "DEPRECATED", "", "[]"),
			},
			wantErr:  true,
			expected: []string{"chain ends at DEPRECATED atom [[rule_b]]"},
		},
		{
			name: "chain through a DEPRECATED atom ends at a live atom",
			files: map[string]string{
				"rule_a.atom.md": retirementAtomSource("rule_a", "DEPRECATED", "rule_b", "[]"),
				"rule_b.atom.md": retirementAtomSource("rule_b", "DEPRECATED", "rule_c", "[]"),
				"rule_c.atom.md": retirementAtomSource("rule_c", "STABLE", "", "[]"),
			},
			wantErr: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, err := lintProject(t, tc.files)
			if tc.wantErr && err == nil {
				t.Fatalf("expected lint failure, got none (output: %s)", out)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("expected lint to pass, got %v: %s", err, out)
			}
			for _, e := range tc.expected {
				if !strings.Contains(out, e) {
					t.Errorf("expected output to contain %q, got: %s", e, out)
				}
			}
			for _, a := range tc.absent {
				if strings.Contains(out, a) {
					t.Errorf("expected output not to contain %q, got: %s", a, out)
				}
			}
		})
	}
}

// @test-link [[specification_atd_atom_retirement]]
// @test-link [[service_atd_lint]]
func TestLintWarnsOnLinksToDeprecatedAtoms(t *testing.T) {
	cases := []struct {
		name     string
		files    map[string]string
		expected []string
	}{
		{
			name: "replacement named",
			files: map[string]string{
				"rule_old.atom.md":   retirementAtomSource("rule_old", "DEPRECATED", "rule_new", "[]"),
				"rule_new.atom.md":   retirementAtomSource("rule_new", "STABLE", "", "[]"),
				"rule_child.atom.md": retirementAtomSource("rule_child", "DRAFT", "", "\n  - [[rule_old]]"),
				"impl.go":            "package x\n\n// @spec-link [[rule_old]]\nfunc F() {}\n",
				"impl_test.go":       "package x\n\n// @test-link [[rule_old]]\nfunc TestF() {}\n",
			},
			expected: []string{
				"[WARNINGS: links to DEPRECATED atoms]",
				"[rule_child] parent link to DEPRECATED atom [[rule_old]]: superseded by [[rule_new]]",
				"impl.go:3 @spec-link to DEPRECATED atom [[rule_old]]: superseded by [[rule_new]]",
				"impl_test.go:3 @test-link to DEPRECATED atom [[rule_old]]: superseded by [[rule_new]]",
			},
		},
		{
			name: "replacement resolved through the chain",
			files: map[string]string{
				"rule_old.atom.md":   retirementAtomSource("rule_old", "DEPRECATED", "rule_mid", "[]"),
				"rule_mid.atom.md":   retirementAtomSource("rule_mid", "DEPRECATED", "rule_new", "[]"),
				"rule_new.atom.md":   retirementAtomSource("rule_new", "STABLE", "", "[]"),
				"rule_child.atom.md": retirementAtomSource("rule_child", "DRAFT", "", "\n  - [[rule_old]]"),
			},
			expected: []string{"[rule_child] parent link to DEPRECATED atom [[rule_old]]: superseded by [[rule_new]]"},
		},
		{
			name: "no replacement",
			files: map[string]string{
				"rule_old.atom.md":   retirementAtomSource("rule_old", "DEPRECATED", "", "[]"),
				"rule_child.atom.md": retirementAtomSource("rule_child", "DRAFT", "", "\n  - [[rule_old]]"),
			},
			expected: []string{"[rule_child] parent link to DEPRECATED atom [[rule_old]]: no replacement named"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, err := lintProject(t, tc.files)
			if err != nil {
				t.Fatalf("links to DEPRECATED atoms must warn, not fail; got %v: %s", err, out)
			}
			for _, e := range tc.expected {
				if !strings.Contains(out, e) {
					t.Errorf("expected output to contain %q, got: %s", e, out)
				}
			}
		})
	}
}

// @test-link [[specification_atd_atom_retirement]]
func TestLintNoWarningWithoutDeprecatedLinks(t *testing.T) {
	out, err := lintProject(t, map[string]string{
		"rule_old.atom.md": retirementAtomSource("rule_old", "DEPRECATED", "rule_new", "[]"),
		"rule_new.atom.md": retirementAtomSource("rule_new", "STABLE", "", "[]"),
	})
	if err != nil || out != "" {
		t.Fatalf("expected a clean pass, got err=%v out=%q", err, out)
	}
}
