package cmd

// Scenario tests against the fixture corpus (test_atd_07_26.md §3.2, §4),
// through the commands. Each Test* function below implements exactly one
// scenario from the catalog and cites its scenario id in its name and doc
// comment. All run against a copy of atd/testdata/fixture_project (or
// fixture_workspace), each command as a process of its own, so t.Parallel()
// is safe. The map scenarios are the exception: they need the fake provider
// and run in this process.

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	"atd-tools/pkg/atom"
	"atd-tools/pkg/testutil"
)

// ── shared helpers ─────────────────────────────────────────────────────

// checkRow is a parsed row of the table `check` prints. Scenario tests parse
// the text, since the text is what a caller gets.
type checkRow struct {
	AtomID string
	Impl   int
	Tests  int
	Status string
}

// parseCheckReport reads the ID, the two counts and the status of each row,
// and nothing between them, so that the Semantic column can go.
func parseCheckReport(t *testing.T, text string) []checkRow {
	t.Helper()
	var rows []checkRow
	sepCount := 0
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "----") {
			sepCount++
			continue
		}
		fields := strings.Fields(line)
		if sepCount != 1 || len(fields) < 4 {
			continue
		}
		impl, _ := strconv.Atoi(fields[1])
		tests, _ := strconv.Atoi(fields[2])
		rows = append(rows, checkRow{AtomID: fields[0], Impl: impl, Tests: tests, Status: fields[len(fields)-1]})
	}
	return rows
}

// checkAtom runs `check --atom` and returns its single row.
func checkAtom(t *testing.T, dir, id string) checkRow {
	t.Helper()
	rows := parseCheckReport(t, atdOK(t, dir, "check", "--atom", id))
	if len(rows) != 1 {
		t.Fatalf("expected exactly 1 check row for %s, got %+v", id, rows)
	}
	return rows[0]
}

type traced struct {
	TargetID string `json:"target_id"`
	Health   struct {
		HasBusinessOrigin bool `json:"has_business_origin"`
	} `json:"health_summary"`
	GraphSlice struct {
		Parents    []string `json:"parents"`
		Dependents []string `json:"dependents"`
		CodeLinks  []string `json:"code_links"`
		TestLinks  []string `json:"test_links"`
	} `json:"graph_slice"`
}

// ── S1: id-form resolution (E1, "resolve or shout") ────────────────────

// TestScenario_S1_IDFormResolution pins test_atd_07_26.md §4 S1: for check,
// trace, links and query, an id and its TYPE_-prefixed form give the same
// answer, and a nonsense id errors loudly, naming the input. It runs on a
// project alone, where explorer resolves the prefix itself, and on a
// workspace member, where the workspace resolver does.
//
// @test-link [[service_atd_check]]
// @test-link [[service_atd_trace]]
func TestScenario_S1_IDFormResolution(t *testing.T) {
	t.Parallel()
	t.Run("standalone_project", func(t *testing.T) {
		t.Parallel()
		sb := testutil.Sandbox(t, "fixture_project")
		idForms(t, sb.Root, "api_zzfix_beta", "api_api_zzfix_beta", "api_zzfix_does_not_exist_at_all")

		// query is a lookup on the id field: it errors on a total miss.
		var matches []atom.AtomData
		decodeJSON(t, atdOK(t, sb.Root, "query", "-f", "id", "-s", "api_zzfix_beta"), &matches)
		if len(matches) != 1 || matches[0].ID != "api_zzfix_beta" {
			t.Fatalf("query id=api_zzfix_beta = %+v, want exactly that atom", matches)
		}
		wantExit(t, atdCmd(t, sb.Root, "query", "-f", "id", "-s", "api_zzfix_does_not_exist_at_all"),
			1, "api_zzfix_does_not_exist_at_all")
	})
	t.Run("workspace_project", func(t *testing.T) {
		t.Parallel()
		a := testutil.Sandbox(t, "fixture_workspace").Sub("zzfix_a")
		const id = "req_zzfix_ws_alpha"
		idForms(t, a.Root, id, "requirement_"+id, "req_zzfix_ws_totally_bogus")
		if row := checkAtom(t, a.Root, id); row.Impl != 1 || row.Tests != 1 {
			t.Errorf("expected 1 impl / 1 test, got %+v", row)
		}
	})
}

func idForms(t *testing.T, dir, id, prefixed, nonsense string) {
	t.Helper()
	for _, args := range [][]string{{"check", "--atom"}, {"trace"}, {"links", "--atom"}} {
		with := func(atomID string) []string { return append(slices.Clone(args), atomID) }
		want := atdOK(t, dir, with(id)...)
		if got := atdOK(t, dir, with(prefixed)...); got != want {
			t.Errorf("%v: %s and %s differ:\n%s\n---\n%s", args, id, prefixed, want, got)
		}
		wantExit(t, atdCmd(t, dir, with(nonsense)...), 1, nonsense)
	}
}

// ── S2: check --file dedup ──────────────────────────────────────────────

// TestScenario_S2_CheckFileDedup pins test_atd_07_26.md §4 S2: `check --file`
// must list each spec-linked atom exactly once, even when that file tags
// the same atom more than once (src/beta.go tags api_zzfix_beta twice).
//
// @test-link [[service_atd_check]]
func TestScenario_S2_CheckFileDedup(t *testing.T) {
	t.Parallel()
	sb := testutil.Sandbox(t, "fixture_project")

	rows := parseCheckReport(t, atdOK(t, sb.Root, "check", "--file", "src/beta.go"))
	want := []checkRow{{AtomID: "api_zzfix_beta", Impl: 2, Tests: 1, Status: "OK"}}
	if !slices.Equal(rows, want) {
		t.Errorf("check --file src/beta.go = %+v, want %+v", rows, want)
	}
}

// ── S3: consistency oracle ───────────────────────────────────────────────

// TestScenario_S3_ConsistencyOracle pins test_atd_07_26.md §4 S3: for every
// atom in the fixture, check, trace, and query must agree on impl-link and
// test-link presence -- the literal E2 defect shape ("trace/check/query
// disagreement").
//
// check and query draw from identical underlying data
// (Explorer.SpecLinksForAtom/TestLinksForAtom and
// AtomData.Implementations/HasTests respectively) and are compared for
// exact agreement on every atom, with no exceptions.
//
// trace is compared too, but only for atoms with no dependents: trace's
// CodeLinks/TestLinks aggregate the target's own links WITH every
// dependent's (pkg/exploration/trace.go's processNode loop over
// snap.GraphSlice.Dependents) as a deliberate rollup for BUSINESS/
// ARCHITECTURE ancestry health -- a wider, non-comparable metric for any
// atom that itself has dependents. Comparing only leaf atoms keeps the
// check honest rather than asserting a false equality across differently
// scoped metrics.
func TestScenario_S3_ConsistencyOracle(t *testing.T) {
	t.Parallel()
	sb := testutil.Sandbox(t, "fixture_project")

	atomFiles, err := filepath.Glob(filepath.Join(sb.DocsDir, "*.atom.md"))
	if err != nil || len(atomFiles) == 0 {
		t.Fatalf("failed to glob fixture atoms: %v (found %d)", err, len(atomFiles))
	}

	var ids []string
	hasDependents := map[string]bool{}
	for _, f := range atomFiles {
		a, err := atom.Parse(f)
		if err != nil {
			t.Fatalf("parsing fixture atom %s: %v", f, err)
		}
		ids = append(ids, a.ID)
		if len(a.Dependents) > 0 {
			hasDependents[a.ID] = true
		}
	}
	sort.Strings(ids)

	for _, id := range ids {
		id := id
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			row := checkAtom(t, sb.Root, id)

			var atoms []atom.AtomData
			decodeJSON(t, atdOK(t, sb.Root, "query", "-f", "id", "-s", id), &atoms)
			i := slices.IndexFunc(atoms, func(a atom.AtomData) bool { return a.ID == id })
			if i < 0 {
				t.Fatalf("query id=%s returned no exact match among %d result(s)", id, len(atoms))
			}
			if row.Impl != len(atoms[i].Implementations) {
				t.Errorf("check/query disagree on impl-link count for %s: check=%d query=%d", id, row.Impl, len(atoms[i].Implementations))
			}
			if (row.Tests > 0) != atoms[i].HasTests {
				t.Errorf("check/query disagree on has-test for %s: check tests=%d query has_tests=%v", id, row.Tests, atoms[i].HasTests)
			}

			var snap traced
			decodeJSON(t, atdOK(t, sb.Root, "trace", id), &snap)
			if hasDependents[id] {
				// Wider rollup metric -- resolves fine, not compared 1:1.
				return
			}
			if (len(snap.GraphSlice.CodeLinks) > 0) != (row.Impl > 0) {
				t.Errorf("check/trace disagree on has-impl for leaf atom %s: check impl=%d trace code_links=%v", id, row.Impl, snap.GraphSlice.CodeLinks)
			}
			if (len(snap.GraphSlice.TestLinks) > 0) != (row.Tests > 0) {
				t.Errorf("check/trace disagree on has-test for leaf atom %s: check tests=%d trace test_links=%v", id, row.Tests, snap.GraphSlice.TestLinks)
			}
		})
	}
}

// ── S4: STABLE+BUSINESS governance guard ────────────────────────────────

// TestScenario_S4_StableBusinessGuard pins test_atd_07_26.md §4 S4: `update`
// on a STABLE BUSINESS atom is refused with an actionable message; --force
// overrides it; a DRAFT BUSINESS atom sees no friction at all.
//
// @test-link [[service_atd_update]]
func TestScenario_S4_StableBusinessGuard(t *testing.T) {
	t.Parallel()
	sb := testutil.Sandbox(t, "fixture_project")
	reqAlphaPath := filepath.Join(sb.DocsDir, "req_zzfix_alpha.atom.md")
	reqDraftPath := filepath.Join(sb.DocsDir, "req_zzfix_draft.atom.md")
	priority := func(t *testing.T, path, want string) {
		t.Helper()
		a, err := atom.Parse(path)
		if err != nil {
			t.Fatalf("re-parsing updated atom: %v", err)
		}
		if a.Priority != want {
			t.Errorf("priority = %q, want %q", a.Priority, want)
		}
	}

	t.Run("stable_business_refused_without_force", func(t *testing.T) {
		before := readTestFile(t, reqAlphaPath)
		r := atdCmd(t, sb.Root, "update", "--file", reqAlphaPath, "--set", "priority=1")
		wantExit(t, r, 1, "req_zzfix_alpha", "--force")
		if readTestFile(t, reqAlphaPath) != before {
			t.Error("the refused update changed the atom")
		}
	})

	t.Run("stable_business_succeeds_with_force", func(t *testing.T) {
		atdOK(t, sb.Root, "update", "--file", reqAlphaPath, "--set", "priority=1", "--force")
		priority(t, reqAlphaPath, "1")
	})

	t.Run("draft_atom_no_friction", func(t *testing.T) {
		atdOK(t, sb.Root, "update", "--file", reqDraftPath, "--set", "priority=2")
		priority(t, reqDraftPath, "2")
	})
}

// ── S5: governance lint ──────────────────────────────────────────────────

// TestScenario_S5_GovernanceLint pins test_atd_07_26.md §4 S5: a corpus
// with 0 CONTRACT atoms errors; 2 CONTRACT atoms errors; a non-canonical
// type (FOO) errors naming the offending atom; the sanctioned-union types
// SERVICE/USAGE do not error.
//
// These use ad-hoc temp corpora (not fixture_project) since the atom
// content/count IS the thing under test here, per the harness's own
// guidance ("no test constructs atoms inline unless the atom's content is
// the thing under test").
func TestScenario_S5_GovernanceLint(t *testing.T) {
	t.Run("zero_contracts_errors", func(t *testing.T) {
		t.Parallel()
		root, docsDir := newGovFixture(t)
		writeGovAtom(t, docsDir, "req_zzfix_gov_a", "REQUIREMENT", "BUSINESS", "STABLE", nil)

		res := atdCmd(t, root, "lint", docsDir)
		if res.Code != 1 {
			t.Fatal("expected a lint error for a corpus with 0 CONTRACT atoms and a BUSINESS atom present")
		}
		if !strings.Contains(res.Out, "CONTRACT") {
			t.Errorf("expected lint output to mention the missing CONTRACT, got:\n%s", res.Out)
		}
	})

	t.Run("two_contracts_errors", func(t *testing.T) {
		t.Parallel()
		root, docsDir := newGovFixture(t)
		writeGovAtom(t, docsDir, "contract_zzfix_gov_one", "CONTRACT", "BUSINESS", "STABLE", nil)
		writeGovAtom(t, docsDir, "contract_zzfix_gov_two", "CONTRACT", "BUSINESS", "STABLE", nil)
		writeGovAtom(t, docsDir, "vision_zzfix_gov", "VISION", "BUSINESS", "STABLE", nil)

		res := atdCmd(t, root, "lint", docsDir)
		if res.Code != 1 {
			t.Fatal("expected a lint error for a corpus with 2 CONTRACT atoms")
		}
		if !strings.Contains(res.Out, "Multiple CONTRACT atoms") {
			t.Errorf("expected lint output to name the multiple-CONTRACT violation, got:\n%s", res.Out)
		}
	})

	t.Run("non_canonical_type_errors_naming_the_atom", func(t *testing.T) {
		t.Parallel()
		root, docsDir := newGovFixture(t)
		writeGovAtom(t, docsDir, "zzfix_gov_bad_type", "FOO", "ARCHITECTURE", "STABLE", nil)

		res := atdCmd(t, root, "lint", docsDir)
		if res.Code != 1 {
			t.Fatal("expected a lint error for a non-canonical type FOO")
		}
		if !strings.Contains(res.Out, "zzfix_gov_bad_type") {
			t.Errorf("expected lint output to name the offending atom, got:\n%s", res.Out)
		}
		if !strings.Contains(res.Out, "Non-canonical type: FOO") {
			t.Errorf("expected lint output to name the bad type FOO, got:\n%s", res.Out)
		}
	})

	t.Run("service_and_usage_are_sanctioned_no_error", func(t *testing.T) {
		t.Parallel()
		root, docsDir := newGovFixture(t)
		writeGovAtom(t, docsDir, "zzfix_gov_service", "SERVICE", "ARCHITECTURE", "STABLE", nil)
		writeGovAtom(t, docsDir, "zzfix_gov_usage", "USAGE", "ARCHITECTURE", "STABLE", nil)

		res := atdCmd(t, root, "lint", docsDir)
		if res.Code != 0 {
			t.Errorf("expected SERVICE/USAGE types to lint clean, got exit %d\n%s", res.Code, res.All())
		}
	})
}

func newGovFixture(t *testing.T) (root, docsDir string) {
	t.Helper()
	root = t.TempDir()
	if err := os.WriteFile(filepath.Join(root, ".atd"), []byte("{}"), 0644); err != nil {
		t.Fatal(err)
	}
	docsDir = filepath.Join(root, "docs")
	if err := os.MkdirAll(docsDir, 0755); err != nil {
		t.Fatal(err)
	}
	return root, docsDir
}

func writeGovAtom(t *testing.T, docsDir, id, atomType, layer, status string, parents []string) {
	t.Helper()
	parentsYAML := "[]"
	if len(parents) > 0 {
		var b strings.Builder
		for _, p := range parents {
			b.WriteString(fmt.Sprintf("\n  - [[%s]]", p))
		}
		parentsYAML = b.String()
	}
	content := fmt.Sprintf(`---
id: %s
human_name: "%s"
type: %s
layer: %s
version: 1.0
status: %s
priority: 3
tags: [zzfix]
parents: %s
dependents: []
---

# %s

## INTENT
Intent for %s.

## THE RULE / LOGIC
Logic for %s.

## TECHNICAL INTERFACE
- **Code Tag:** `+"`"+`@spec-link [[%s]]`+"`"+`

## EXPECTATION
Expectation for %s.
`, id, id, atomType, layer, status, parentsYAML, id, id, id, id, id)
	if err := os.WriteFile(filepath.Join(docsDir, id+".atom.md"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

// ── S7: rename propagation ────────────────────────────────────────────

// TestScenario_S7_RenamePropagation pins test_atd_07_26.md §4 S7: `update
// --set id=...` on an atom with two inbound [[refs]] (one in another atom's
// frontmatter parents:, one in a third atom's body prose) renames the file
// per convention, rewrites both refs, and leaves the corpus lint-clean.
//
// @test-link [[service_atd_update]]
func TestScenario_S7_RenamePropagation(t *testing.T) {
	t.Parallel()
	sb := testutil.Sandbox(t, "fixture_project")

	const oldID = "req_zzfix_alpha"
	// Deliberately already carries the REQUIREMENT type's full-word naming
	// convention atom.Update enforces (see pkg/atom/update.go's prefix
	// check), so the rename lands exactly on this id with no incidental
	// re-mangling unrelated to what this test is pinning.
	const newID = "requirement_zzfix_alpha_renamed"

	oldPath := filepath.Join(sb.DocsDir, oldID+".atom.md")
	newPath := filepath.Join(sb.DocsDir, newID+".atom.md")

	// req_zzfix_alpha is STABLE+BUSINESS: force is required (S4 covers the
	// refusal itself; this test is about propagation, not the guard).
	atdOK(t, sb.Root, "update", "--file", oldPath, "--set", "id="+newID, "--force")

	if _, err := os.Stat(oldPath); !os.IsNotExist(err) {
		t.Errorf("expected old file %s to be gone (stat err: %v)", oldPath, err)
	}
	if _, err := os.Stat(newPath); err != nil {
		t.Fatalf("expected renamed file %s to exist: %v", newPath, err)
	}

	for name, where := range map[string]string{
		"api_zzfix_beta.atom.md":      "frontmatter parents: ref",
		"rule_zzfix_untested.atom.md": "body prose ref",
	} {
		doc := readTestFile(t, filepath.Join(sb.DocsDir, name))
		if strings.Contains(doc, "[["+oldID+"]]") {
			t.Errorf("%s (%s) still references old id [[%s]]", name, where, oldID)
		}
		if !strings.Contains(doc, "[["+newID+"]]") {
			t.Errorf("%s was not rewritten to reference [[%s]]", name, newID)
		}
	}

	wantExit(t, atdCmd(t, sb.Root, "lint"), 0)
}

// ── S8: orphan / gaps ────────────────────────────────────────────────────

// TestScenario_S8_OrphanGaps pins test_atd_07_26.md §4 S8: `crawl --gaps`
// reports exactly the orphan mechanic, with no false positives on the covered
// chain; the untested rule's missing test-link is a distinct state check/lint
// surface (crawl's gaps detect missing *implementation*, not missing *tests*
// -- see comment inline).
//
// @test-link [[service_atd_crawl]]
func TestScenario_S8_OrphanGaps(t *testing.T) {
	t.Parallel()
	sb := testutil.Sandbox(t, "fixture_project")

	var report GapReport
	decodeJSON(t, atdOK(t, sb.Root, "crawl", "--gaps"), &report)
	if !slices.Equal(report.OrphanedAtoms, []string{"mech_zzfix_orphan"}) {
		t.Errorf("expected exactly [mech_zzfix_orphan], got %v", report.OrphanedAtoms)
	}

	// crawl --gaps detects missing IMPLEMENTATION only (IsOrphan,
	// pkg/exploration/orphan.go); a missing TEST-link is a distinct state
	// that check (and lint's IMPLEMENTATION-layer traceability-gap rule)
	// surface as NO_TESTS. Together these are the two facets of "gaps"
	// S8 asks for.
	row := checkAtom(t, sb.Root, "rule_zzfix_untested")
	if row.Impl == 0 || row.Tests != 0 || row.Status != "NO_TESTS" {
		t.Errorf("expected rule_zzfix_untested to show impl>0, tests=0, status NO_TESTS, got: %+v", row)
	}
}

// ── S9: trace ────────────────────────────────────────────────────────────

// TestScenario_S9_TraceAncestry: `trace` walks up and down from any atom of
// the chain, and takes exactly one id.
//
// @test-link [[service_atd_trace]]
func TestScenario_S9_TraceAncestry(t *testing.T) {
	t.Parallel()
	sb := testutil.Sandbox(t, "fixture_project")

	var top traced
	decodeJSON(t, atdOK(t, sb.Root, "trace", "req_zzfix_alpha"), &top)
	down := slices.Clone(top.GraphSlice.Dependents)
	slices.Sort(down)
	if want := []string{"api_zzfix_beta", "mech_zzfix_gamma", "rule_zzfix_untested"}; !slices.Equal(down, want) {
		t.Errorf("dependents of the requirement = %v, want %v", down, want)
	}
	if !top.Health.HasBusinessOrigin || len(top.GraphSlice.Parents) != 0 {
		t.Errorf("a BUSINESS atom is its own origin and has no parent here: %+v", top)
	}

	var leaf traced
	decodeJSON(t, atdOK(t, sb.Root, "trace", "mech_zzfix_gamma"), &leaf)
	up := slices.Clone(leaf.GraphSlice.Parents)
	slices.Sort(up)
	if want := []string{"api_zzfix_beta", "req_zzfix_alpha"}; !slices.Equal(up, want) || !leaf.Health.HasBusinessOrigin {
		t.Errorf("ancestry of the leaf = %v (business origin %v), want %v", up, leaf.Health.HasBusinessOrigin, want)
	}

	wantExit(t, atdCmd(t, sb.Root, "trace"), 1, "accepts 1 arg(s), received 0")
}

// ── S12: map ─────────────────────────────────────────────────────────────

// TestScenario_S12_Map: `map --file` recommends atoms for a file, and with
// --atom says how far the file implements that atom.
func TestScenario_S12_Map(t *testing.T) {
	t.Run("discover", func(t *testing.T) {
		_, fake, _ := modelProject(t)
		indexOnce(t)
		fake.SetSequence(`{"intent": "Returns a constant."}`,
			`{"recommendations": ["api_zzfix_beta"], "rationale": "zzfix-rationale"}`)

		out, err := runInProcess(t, "map", "--file", "src/beta.go")
		if err != nil {
			t.Fatalf("map --file: %v\n%s", err, out)
		}
		wantLine(t, out, "api_zzfix_beta")
		if calls := fake.Calls(); len(calls) != 2 || !strings.Contains(calls[1].Prompt, "BetaHelper") {
			t.Errorf("expected two model calls, the second about the file: %d", len(calls))
		}
	})

	t.Run("confirm", func(t *testing.T) {
		_, fake, _ := modelProject(t)
		fake.SetJSON(`{"Confidence": 70, "Mismatches": [{"aspect": "locking", "expected": "mutex", "found": "none"}]}`)

		out, err := runInProcess(t, "map", "--file", "src/beta.go", "--atom", "api_zzfix_beta")
		if err != nil {
			t.Fatalf("map --atom: %v\n%s", err, out)
		}
		wantLine(t, out, "70")
		wantLine(t, out, "locking")
		calls := fake.Calls()
		if len(calls) != 1 || !strings.Contains(calls[0].Prompt, "BetaHelper") || !strings.Contains(calls[0].Prompt, "zzfix Beta API") {
			t.Errorf("expected one model call holding the file and the atom, got %d", len(calls))
		}
	})

	t.Run("without_a_file", func(t *testing.T) {
		t.Parallel()
		sb := testutil.Sandbox(t, "fixture_project")
		wantExit(t, atdCmd(t, sb.Root, "map", "--atom", "api_zzfix_beta"), 1, "--file is required")
	})
}

// ── S13: diff mode ────────────────────────────────────────────────────

// TestScenario_S13_DiffMode pins test_atd_07_26.md §4 S13: with the
// sandbox under git, an uncommitted source-file edit makes `check` flag
// exactly the touched atom; an uncommitted atom-file edit flags that atom's
// code-side coverage -- the bidirectional promise itself.
//
// @test-link [[service_atd_check]]
func TestScenario_S13_DiffMode(t *testing.T) {
	t.Parallel()
	t.Run("code_change_flags_touched_atom", func(t *testing.T) {
		t.Parallel()
		sb := gitProject(t)
		// The edit is inside Beta(), the declaration that carries the tag:
		// a change scope is made of the declarations the change touched.
		editTestFile(t, sb.Root, "src/beta.go", "return 42", "return 42 // uncommitted change for S13")

		rows := parseCheckReport(t, atdOK(t, sb.Root, "check"))
		if len(rows) != 1 || rows[0].AtomID != "api_zzfix_beta" {
			t.Errorf("expected check to flag exactly api_zzfix_beta, got: %+v", rows)
		}
	})

	t.Run("atom_change_flags_the_code_side", func(t *testing.T) {
		t.Parallel()
		sb := gitProject(t)
		atomPath := filepath.Join(sb.DocsDir, "api_zzfix_beta.atom.md")
		writeTestFile(t, sb.Root, "docs/api_zzfix_beta.atom.md",
			readTestFile(t, atomPath)+"\n<!-- uncommitted doc edit for S13 -->\n")

		rows := parseCheckReport(t, atdOK(t, sb.Root, "check"))
		if len(rows) != 1 || rows[0].AtomID != "api_zzfix_beta" {
			t.Fatalf("expected check to flag api_zzfix_beta, got: %+v", rows)
		}
		if rows[0].Impl == 0 {
			t.Errorf("expected api_zzfix_beta's code-side coverage (impl>0) to be shown, got: %+v", rows[0])
		}
	})
}
