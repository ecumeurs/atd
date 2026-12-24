package cmd

// Golden-file tests for report-shaped output (test_atd_07_26.md §3.2, §6
// WP-2 deliverable #5). Run with `go test ./... -update` to (re)generate
// testdata/golden/*; two consecutive -update runs must produce byte-
// identical files (WP-2 AC) -- which is exactly what the row/key
// normalization below exists to guarantee against the real, observed
// nondeterminism in the underlying report builders (see comments inline).

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"testing"

	"atd-tools/pkg/coverage"
	"atd-tools/pkg/testutil"
)

// TestGolden_CheckFull goldens `check --full` against fixture_project.
//
// coverage.Run's `full` branch now sorts atom ids itself
// (test_atd_07_26.md §8.3 #5 -- row order used to come directly from
// ranging over explorer.Graph.Atoms, a Go map, so raw report text was NOT
// stable run to run even though every row's content was). The sort here is
// therefore redundant with the source but kept as a defensive belt-and-
// braces for the "-update twice produces no diff" AC, and it keeps the
// golden diffable/meaningful (a real regression shows as a content change,
// not a reshuffle).
func TestGolden_CheckFull(t *testing.T) {
	t.Parallel()
	sb := testutil.Sandbox(t, "fixture_project")

	res := sb.Run(func() (string, error) {
		r, err := coverage.Run(coverage.Options{DocsDir: sb.DocsDir, Full: true})
		if err != nil {
			return "", err
		}
		return r.Text, nil
	})
	if res.Err != nil {
		t.Fatalf("check --full: %v", res.Err)
	}

	rows := parseCheckReport(t, res.Output)
	sort.Slice(rows, func(i, j int) bool { return rows[i].AtomID < rows[j].AtomID })

	var out strings.Builder
	out.WriteString("# check --full (sorted by atom id for golden stability)\n")
	for _, r := range rows {
		fmt.Fprintf(&out, "%-24s impl=%d tests=%d status=%s\n", r.AtomID, r.Impl, r.Tests, r.Status)
	}

	sb.Golden(t, "check_full.txt", out.String())
}

// TestGolden_CheckFullText pins the text `check --full` prints, which the
// parsed rows of check_full.txt don't.
//
// @test-link [[service_atd_check]]
func TestGolden_CheckFullText(t *testing.T) {
	t.Parallel()
	sb := testutil.Sandbox(t, "fixture_project")

	sb.Golden(t, "check_full_text.txt", atdOK(t, sb.Root, "check", "--full"))
}

// TestGolden_Lint goldens `lint` against fixture_project, which is
// deliberately lint-clean (S7's rename-propagation scenario depends on
// that baseline). runLint returns ("", nil) on success -- the CLI's
// "All atoms passed structural validation." message is printed by the
// cobra command itself, not returned by runLint -- so the golden pins
// that same success message for readability.
func TestGolden_Lint(t *testing.T) {
	t.Parallel()
	sb := testutil.Sandbox(t, "fixture_project")

	res := sb.Run(func() (string, error) { return runLint(sb.DocsDir) })

	out := res.Output
	if res.Err == nil {
		out = "OK: All atoms passed structural validation.\n"
	}
	sb.Golden(t, "lint.txt", out)
}

// TestGolden_Stats goldens `stats` against fixture_project.
//
// Regression test for test_atd_07_26.md §8.3 defect #7: runStats
// (cmd/atd/cmd/stats.go) used to build its explorer via
// exploration.NewExplorer(".", docsDir) -- the literal string ".", ignoring
// both the srcPath parameter and config.ProjectRoot(). Since Explorer.Load
// walks ProjectRoot for every file (atoms and links alike, see
// pkg/exploration/explorer.go), calling runStats from a test process used
// to scan the test binary's own working directory instead of any sandbox
// passed via parameters -- a read-only cousin of the I-1 cwd-anchoring
// hazard (test_atd_07_26.md §2.1), just without the destructive write. A
// prior version of this test worked around the bug with an explicit
// os.Chdir(sb.Root)/restore dance (mirroring
// cmd/atd/cmd/workspace_integration_test.go). Now that runStats passes
// srcPath straight through to NewExplorer -- which falls back to
// config.ProjectRoot() when srcPath is "", exactly what sb.Run's
// config.LoadFromDir(sb.Root) sets up -- the chdir workaround is gone and
// this test is back to the plain Sandbox/Run/Golden shape the other golden
// tests use. KNOWN DEFECT expectation changed: if this test starts failing
// because runStats silently resolves against the process cwd again,
// runStats has regressed to hardcoding "." (or an equivalent) and must be
// fixed instead of reintroducing the chdir workaround.
func TestGolden_Stats(t *testing.T) {
	t.Parallel()
	sb := testutil.Sandbox(t, "fixture_project")

	res := sb.Run(func() (string, error) { return runStats("", sb.DocsDir, false) })
	if res.Err != nil {
		t.Fatalf("stats: %v", res.Err)
	}
	sb.Golden(t, "stats.json", res.Output)
}

// TestGolden_TraceJSON is the stored example of what `trace` prints, on an
// atom with both a parent and a dependent. The VS Code extension's tests read
// it.
//
// @test-link [[service_atd_trace]]
func TestGolden_TraceJSON(t *testing.T) {
	t.Parallel()
	sb := testutil.Sandbox(t, "fixture_project")

	sb.Golden(t, "trace.json", atdOK(t, sb.Root, "trace", "api_zzfix_beta"))
}

// TestGolden_CrawlJSON is the stored example of what `crawl` prints. The
// `heatmap` and `bloating` fields are left out of it: they are settings an atom
// may carry, not part of the graph a reader of the example relies on.
//
// @test-link [[service_atd_crawl]]
func TestGolden_CrawlJSON(t *testing.T) {
	t.Parallel()
	sb := testutil.Sandbox(t, "fixture_project")

	var graph struct {
		Atoms map[string]map[string]any `json:"atoms"`
	}
	decodeJSON(t, atdOK(t, sb.Root, "crawl"), &graph)
	for _, a := range graph.Atoms {
		delete(a, "heatmap")
		delete(a, "bloating")
	}
	out, err := json.MarshalIndent(graph, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	sb.Golden(t, "crawl.json", string(out)+"\n")
}

// TestGolden_UpdateRename is the stored example of what `update` prints after
// a rename. The atom renamed carries no code tag, so the example holds for
// the tag propagation that is still to be built.
//
// @test-link [[service_atd_update]]
func TestGolden_UpdateRename(t *testing.T) {
	t.Parallel()
	sb := testutil.Sandbox(t, "fixture_project")

	sb.Golden(t, "update_rename.txt", atdOK(t, sb.Root, "update", "--file", "docs/req_zzfix_alpha.atom.md",
		"--set", "id=requirement_zzfix_alpha_renamed", "--force"))
}
