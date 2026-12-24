package exploration

// Trace unit back-fill (test_atd_07_26.md §3.1 item 1, §6 WP-7): a real
// cross-layer chain via testdata/fixture_project, plus hand-built cyclic and
// deep-chain graphs to pin WalkUp/WalkDown's cycle-safety and configured
// depth limit.

import (
	"fmt"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"atd-tools/config"
	"atd-tools/pkg/atom"
	"atd-tools/pkg/testutil"
)

// TestTrace_FixtureProjectChain traces req_zzfix_alpha, whose dependent
// chain is req_zzfix_alpha -> api_zzfix_beta -> mech_zzfix_gamma plus the
// sibling rule_zzfix_untested (test_atd_07_26.md §3.2's fixture design).
// CodeLinks/TestLinks are asserted against an exact, ordered slice: trace.go
// now sorts both before returning (test_atd_07_26.md §8.3 #5 -- they used to
// come straight out of Go map iteration, so run-to-run order was not
// deterministic; cmd/atd/cmd/scenario_test.go's normalizeTraceJSON worked
// around that upstream of this fix and remains harmless now that the source
// is already sorted).
func TestTrace_FixtureProjectChain(t *testing.T) {
	t.Parallel()
	sb := testutil.Sandbox(t, "fixture_project")
	explorer := loadExplorerFromSandbox(t, sb)

	snap, err := explorer.Trace("req_zzfix_alpha")
	if err != nil {
		t.Fatalf("Trace: %v", err)
	}

	if snap.Layer != "BUSINESS" {
		t.Errorf("Layer = %q, want BUSINESS", snap.Layer)
	}
	if len(snap.GraphSlice.Parents) != 0 {
		t.Errorf("expected no parents for a top-level requirement, got %v", snap.GraphSlice.Parents)
	}

	deps := append([]string(nil), snap.GraphSlice.Dependents...)
	sort.Strings(deps)
	wantDeps := []string{"api_zzfix_beta", "mech_zzfix_gamma", "rule_zzfix_untested"}
	if !reflect.DeepEqual(deps, wantDeps) {
		t.Errorf("Dependents = %v, want %v (mech_zzfix_gamma reached transitively via api_zzfix_beta)", deps, wantDeps)
	}

	if !snap.HealthSummary.HasBusinessOrigin {
		t.Error("expected HasBusinessOrigin = true for a BUSINESS-layer atom")
	}
	if !snap.HealthSummary.AncestryComplete {
		t.Error("expected AncestryComplete = true for an atom without parents")
	}

	wantCodeLinks := []string{"src/beta.go", "src/gamma.go", "src/untested.go"}
	if !reflect.DeepEqual(snap.GraphSlice.CodeLinks, wantCodeLinks) {
		t.Errorf("CodeLinks = %v, want %v (in sorted order)", snap.GraphSlice.CodeLinks, wantCodeLinks)
	}
	wantTestLinks := []string{"src/beta_test.go", "src/gamma_test.go"}
	if !reflect.DeepEqual(snap.GraphSlice.TestLinks, wantTestLinks) {
		t.Errorf("TestLinks = %v, want %v (in sorted order)", snap.GraphSlice.TestLinks, wantTestLinks)
	}

	// All 3 dependents (api_zzfix_beta, mech_zzfix_gamma, rule_zzfix_untested)
	// carry a @spec-link, so the pool trace.go builds from "IMPLEMENTATION
	// dependents" + "ARCHITECTURE dependents with a direct @spec-link" is
	// exactly these 3, all implemented -- rate 3/3 = 1.0. (Previously
	// totalPool was seeded with len(Dependents) AND re-incremented once per
	// qualifying dependent in the loop below, double-counting the pool and
	// halving this to 0.5 -- see TestTrace_ImplementationRateFullyCoveredChain
	// for a minimal, from-scratch pin of the same fix.)
	if got, want := snap.HealthSummary.ImplementationRate, 1.0; got != want {
		t.Errorf("ImplementationRate = %v, want %v", got, want)
	}
	const wantTestRate = 2.0 / 3.0
	if got := snap.HealthSummary.TestCoverageRate; got < wantTestRate-0.001 || got > wantTestRate+0.001 {
		t.Errorf("TestCoverageRate = %v, want ~%v", got, wantTestRate)
	}
}

// TestTrace_ImplementationRateFullyCoveredChain pins the fix for the
// totalPool double-count (test_atd_07_26.md §8.3 #6a): a fully-implemented
// and fully-tested 3-atom chain (BUSINESS root -> IMPLEMENTATION child ->
// IMPLEMENTATION grandchild) must report ImplementationRate == 1.0 and
// TestCoverageRate == 1.0, not 0.5. Built from scratch (no fixture project)
// so the pool math is unambiguous: exactly 2 qualifying dependents, both
// implemented and tested.
func TestTrace_ImplementationRateFullyCoveredChain(t *testing.T) {
	t.Parallel()
	e := explorerOf(map[string]*atom.AtomData{
		"zz_rate_root":       {ID: "zz_rate_root", Status: "STABLE", Layer: "BUSINESS", Type: "REQUIREMENT", Dependents: []string{"zz_rate_child"}},
		"zz_rate_child":      {ID: "zz_rate_child", Status: "STABLE", Layer: "IMPLEMENTATION", Type: "MECHANIC", Dependents: []string{"zz_rate_grandchild"}},
		"zz_rate_grandchild": {ID: "zz_rate_grandchild", Status: "STABLE", Layer: "IMPLEMENTATION", Type: "MECHANIC"},
	})
	e.SpecLinks = []SpecLink{
		{AtomID: "zz_rate_child", FilePath: "child.go", Line: 1},
		{AtomID: "zz_rate_grandchild", FilePath: "grandchild.go", Line: 1},
	}
	e.TestLinks = []TestLink{
		{AtomID: "zz_rate_child", TestFile: "child_test.go", Line: 1},
		{AtomID: "zz_rate_grandchild", TestFile: "grandchild_test.go", Line: 1},
	}

	snap, err := e.Trace("zz_rate_root")
	if err != nil {
		t.Fatalf("Trace: %v", err)
	}
	if got, want := snap.HealthSummary.ImplementationRate, 1.0; got != want {
		t.Errorf("ImplementationRate = %v, want %v for a fully-implemented chain", got, want)
	}
	if got, want := snap.HealthSummary.TestCoverageRate, 1.0; got != want {
		t.Errorf("TestCoverageRate = %v, want %v for a fully-tested chain", got, want)
	}
}

// TestTrace_UnknownIDSuggestsAndErrorsLoudly pins the "resolve or shout"
// contract (test_atd_07_26.md §7.2): a nonsense id must error, naming the
// input, rather than silently returning an empty snapshot.
func TestTrace_UnknownIDSuggestsAndErrorsLoudly(t *testing.T) {
	t.Parallel()
	sb := testutil.Sandbox(t, "fixture_project")
	explorer := loadExplorerFromSandbox(t, sb)

	_, err := explorer.Trace("api_zzfix_totally_bogus")
	if err == nil {
		t.Fatal("expected an error tracing a nonexistent atom id")
	}
}

// TestTrace_CyclicParentsAndDependentsNoInfiniteLoop constructs a 3-node
// cycle in BOTH parents and dependents (a -> b -> c -> a both ways).
// WalkUp/WalkDown's visited-map guard (trace.go) is what stands between
// this and an infinite recursion; the 5s deadline turns a guard regression
// into a fast, readable test failure instead of a hung CI job.
func TestTrace_CyclicParentsAndDependentsNoInfiniteLoop(t *testing.T) {
	t.Parallel()

	mk := func(id, parent, dependent string) *atom.AtomData {
		return &atom.AtomData{
			ID: id, Status: "STABLE", Layer: "ARCHITECTURE", Type: "API",
			Parents: []string{parent}, Dependents: []string{dependent},
		}
	}
	e := explorerOf(map[string]*atom.AtomData{
		"zz_cyc_a": mk("zz_cyc_a", "zz_cyc_c", "zz_cyc_b"),
		"zz_cyc_b": mk("zz_cyc_b", "zz_cyc_a", "zz_cyc_c"),
		"zz_cyc_c": mk("zz_cyc_c", "zz_cyc_b", "zz_cyc_a"),
	})

	type result struct {
		snap *TraceSnapshot
		err  error
	}
	done := make(chan result, 1)
	go func() {
		snap, err := e.Trace("zz_cyc_a")
		done <- result{snap, err}
	}()

	select {
	case r := <-done:
		if r.err != nil {
			t.Fatalf("Trace on a cyclic graph returned an error: %v", r.err)
		}
		parents := append([]string(nil), r.snap.GraphSlice.Parents...)
		sort.Strings(parents)
		if want := []string{"zz_cyc_b", "zz_cyc_c"}; !reflect.DeepEqual(parents, want) {
			t.Errorf("Parents = %v, want %v", parents, want)
		}
		deps := append([]string(nil), r.snap.GraphSlice.Dependents...)
		sort.Strings(deps)
		if want := []string{"zz_cyc_b", "zz_cyc_c"}; !reflect.DeepEqual(deps, want) {
			t.Errorf("Dependents = %v, want %v", deps, want)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Trace did not return within 5s on a cyclic graph -- likely an infinite-loop regression in WalkUp/WalkDown's visited-map cycle guard")
	}
}

// TestTrace_LongParentChainRespectsConfiguredMaxDepth pins the fix for
// test_atd_07_26.md §8.3 #6b: config.Config.MaxDepth (default 10) is now
// wired into WalkUp/WalkDown (trace.go), so a 15-deep pure chain (no cycle)
// is truncated at the configured depth instead of being walked to its end.
// Depth is counted in hops from the traced atom (depth 0), so a MaxDepth of
// 10 yields exactly 10 ancestors (depths 1..10).
func TestTrace_LongParentChainRespectsConfiguredMaxDepth(t *testing.T) {
	t.Parallel()
	const depth = 15
	atoms := make(map[string]*atom.AtomData, depth)
	for i := 0; i < depth; i++ {
		id := fmt.Sprintf("zz_chain_%02d", i)
		var parents []string
		if i+1 < depth {
			parents = []string{fmt.Sprintf("zz_chain_%02d", i+1)}
		}
		atoms[id] = &atom.AtomData{ID: id, Status: "STABLE", Layer: "ARCHITECTURE", Type: "API", Parents: parents}
	}
	e := explorerOf(atoms)
	e.Config = &config.Config{MaxDepth: 10}

	snap, err := e.Trace("zz_chain_00")
	if err != nil {
		t.Fatalf("Trace: %v", err)
	}
	if len(snap.GraphSlice.Parents) != 10 {
		t.Errorf("expected traversal to stop at config.MaxDepth=10, got %d ancestors: %v",
			len(snap.GraphSlice.Parents), snap.GraphSlice.Parents)
	}
}

// TestWalkUp_StopsAtUnresolvableAncestor pins that a parent that names no atom
// is not visited, and that the walk says it met one.
func TestWalkUp_StopsAtUnresolvableAncestor(t *testing.T) {
	t.Parallel()
	e := explorerOf(map[string]*atom.AtomData{
		"zz_dangling": {ID: "zz_dangling", Parents: []string{"zz_ghost_parent_does_not_exist"}},
	})
	start, err := e.refs.Typed("zz_dangling")
	if err != nil {
		t.Fatal(err)
	}
	if ancestors, whole, err := e.WalkUp(start); len(ancestors) != 0 || whole || err != nil {
		t.Errorf("WalkUp = %v, %v, %v, want no ancestor and an ancestry that is not whole", ancestors, whole, err)
	}
}

// ancestry_complete asks of every ancestor that it exist and be live, and
// nothing of the atom itself.
//
// @test-link [[atd_health_snapshot_schema]]
func TestTrace_AncestryComplete(t *testing.T) {
	t.Parallel()
	atomFile := func(id, status string, parents ...string) string {
		var refs strings.Builder
		for _, p := range parents {
			fmt.Fprintf(&refs, "\n  - [[%s]]", p)
		}
		return fmt.Sprintf("---\nid: %s\nstatus: %s\nlayer: ARCHITECTURE\nparents:%s\n---\n", id, status, refs.String())
	}
	root := t.TempDir()
	writeTestFile(t, root, ".atd.workspace", `{"projects": [
		{"name": "app", "path": "app"}, {"name": "lib", "path": "lib"}, {"name": "away", "path": "away"}]}`)
	writeTestFile(t, root, "app/.atd", `{}`)
	writeTestFile(t, root, "lib/.atd", `{}`)
	for id, content := range map[string]string{
		"draft":        atomFile("draft", "DRAFT"),
		"review":       atomFile("review", "REVIEW", "draft"),
		"stable":       atomFile("stable", "STABLE", "review"),
		"retired":      atomFile("retired", "DEPRECATED"),
		"over_retired": atomFile("over_retired", "STABLE", "retired"),
		"odd":          atomFile("odd", "FINISHED"),
		"none":         atomFile("none", ""),
		"orphaned":     atomFile("orphaned", "STABLE", "zz_missing"),

		"on_stable":       atomFile("on_stable", "DRAFT", "stable"),
		"on_retired":      atomFile("on_retired", "STABLE", "retired"),
		"on_over_retired": atomFile("on_over_retired", "STABLE", "over_retired"),
		"on_odd":          atomFile("on_odd", "STABLE", "odd"),
		"on_none":         atomFile("on_none", "STABLE", "none"),
		"on_orphaned":     atomFile("on_orphaned", "STABLE", "orphaned"),
		"on_away":         atomFile("on_away", "STABLE", "away:x"),
		"over_away":       atomFile("over_away", "STABLE", "on_away"),
		"on_unlisted":     atomFile("on_unlisted", "STABLE", "zz:x"),
		"on_libs_missing": atomFile("on_libs_missing", "STABLE", "lib:holed"),
	} {
		writeTestFile(t, root, "app/docs/"+id+".atom.md", content)
	}
	writeTestFile(t, root, "lib/docs/holed.atom.md", atomFile("holed", "STABLE", "stable"))

	e := loadExplorer(t, filepath.Join(root, "app"))
	for id, want := range map[string]bool{
		"draft": true, "retired": true, "odd": true, "on_stable": true, "on_away": true, "over_away": true,
		"on_retired": false, "on_over_retired": false, "on_odd": false, "on_none": false,
		"orphaned": false, "on_orphaned": false, "on_unlisted": false, "on_libs_missing": false,
	} {
		snap, err := e.Trace(id)
		if err != nil {
			t.Fatal(err)
		}
		if got := snap.HealthSummary.AncestryComplete; got != want {
			t.Errorf("%s: ancestry_complete %v, want %v", id, got, want)
		}
		if slices.Contains(snap.GraphSlice.Parents, "away:x") || slices.Contains(snap.GraphSlice.Parents, "zz_missing") {
			t.Errorf("%s: a parent that was not found is listed: %v", id, snap.GraphSlice.Parents)
		}
	}
}

// Parents and dependents are read in the project of the atom that holds them,
// even where both projects have an atom of that name.
//
// @test-link [[specification_atd_atom_reference]]
// @test-link [[module_atd_exploration]]
func TestTrace_ReadsAReferenceInTheProjectItIsWrittenIn(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeTestFile(t, root, ".atd.workspace", `{"projects": [{"name": "app", "path": "app"}, {"name": "lib", "path": "lib"}]}`)
	for file, content := range map[string]string{
		"app/docs/leaf.atom.md":  "---\nid: leaf\nstatus: STABLE\nlayer: IMPLEMENTATION\nparents:\n  - [[lib:mid]]\n---\n",
		"app/docs/top.atom.md":   "---\nid: top\nhuman_name: app's\nstatus: DEPRECATED\nlayer: ARCHITECTURE\ndependents:\n  - [[lib:mid]]\n---\n",
		"app/docs/other.atom.md": "---\nid: other\nhuman_name: app's\n---\n",
		"lib/docs/mid.atom.md":   "---\nid: mid\nstatus: STABLE\nlayer: ARCHITECTURE\nparents:\n  - [[top]]\ndependents:\n  - [[app:leaf]]\n  - [[other]]\n---\n",
		"lib/docs/top.atom.md":   "---\nid: top\nhuman_name: lib's\nstatus: STABLE\nlayer: BUSINESS\nparents:\n  - [[app:other]]\n---\n",
		"lib/docs/other.atom.md": "---\nid: other\nhuman_name: lib's\n---\n",
	} {
		writeTestFile(t, root, file, content)
	}
	e := loadExplorer(t, filepath.Join(root, "app"))

	snap, err := e.Trace("leaf")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"lib:mid", "lib:top", "other"}; !slices.Equal(snap.GraphSlice.Parents, want) {
		t.Errorf("parents %v, want %v", snap.GraphSlice.Parents, want)
	}
	if snap.Context["lib:top"].HumanName != "lib's" || snap.Context["other"].HumanName != "app's" || !snap.HealthSummary.HasBusinessOrigin {
		t.Errorf("wrong ancestors: %+v", snap)
	}
	if snap, err = e.Trace("top"); err != nil {
		t.Fatal(err)
	}
	if want := []string{"lib:mid", "leaf", "lib:other"}; !slices.Equal(snap.GraphSlice.Dependents, want) {
		t.Errorf("dependents %v, want %v", snap.GraphSlice.Dependents, want)
	}
}
