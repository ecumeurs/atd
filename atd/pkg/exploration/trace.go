package exploration

import (
	"errors"
	"slices"
	"sort"

	"atd-tools/pkg/atom"
	"atd-tools/pkg/workspace"
)

// Trace gives an atom's ancestors, dependents, files and health.
func (e *Explorer) Trace(typed string) (*TraceSnapshot, error) {
	start, err := e.refs.Typed(typed)
	if err != nil {
		return nil, e.suggesting(err)
	}
	target, err := e.data(start)
	if err != nil {
		return nil, err
	}
	targetID := e.refs.Text(start)
	ancestors, wholeAncestry, err := e.WalkUp(start)
	if err != nil {
		return nil, err
	}
	dependents, _, err := e.WalkDown(start)
	if err != nil {
		return nil, err
	}

	snap := &TraceSnapshot{
		TargetID: targetID,
		Layer:    target.Layer,
		GraphSlice: TraceGraphSlice{
			Parents:    []string{},
			Dependents: []string{},
			CodeLinks:  []string{},
			TestLinks:  []string{},
		},
		Context:  make(map[string]AtomBrief),
		Warnings: []string{},
	}

	addContext := func(id string, node *atom.AtomData) {
		if _, ok := snap.Context[id]; !ok {
			snap.Context[id] = AtomBrief{
				ID:        node.ID,
				HumanName: node.HumanName,
				Type:      node.Type,
				Layer:     node.Layer,
				Intent:    node.Intent,
				Logic:     node.Logic,
				FilePath:  node.FilePath,
			}
		}
	}

	addContext(targetID, target)

	ancestryComplete := wholeAncestry
	for _, r := range ancestors {
		id := e.refs.Text(r.Atom)
		snap.GraphSlice.Parents = append(snap.GraphSlice.Parents, id)
		addContext(id, r.Data)
		ancestryComplete = ancestryComplete && isLive(r.Data)
	}
	for _, r := range dependents {
		id := e.refs.Text(r.Atom)
		snap.GraphSlice.Dependents = append(snap.GraphSlice.Dependents, id)
		addContext(id, r.Data)
	}

	codeFiles := make(map[string]bool)
	testFiles := make(map[string]bool)
	uniqueCodeForTargetOrDescendants := make(map[string]bool)

	processNode := func(id string) {
		for _, sl := range e.SpecLinksForAtom(id) {
			codeFiles[sl.FilePath] = true
			uniqueCodeForTargetOrDescendants[sl.FilePath] = true
		}
		for _, tl := range e.TestLinksForAtom(id) {
			testFiles[tl.TestFile] = true
			uniqueCodeForTargetOrDescendants[tl.TestFile] = true
		}
	}

	processNode(targetID)
	for _, id := range snap.GraphSlice.Dependents {
		processNode(id)
	}

	among := func(atoms []Reached, layer string) bool {
		return slices.ContainsFunc(atoms, func(r Reached) bool { return r.Data.Layer == layer })
	}
	foundArchAnc, foundCustAnc := among(ancestors, "ARCHITECTURE"), among(ancestors, "BUSINESS")
	foundArchDesc, foundImplDesc := among(dependents, "ARCHITECTURE"), among(dependents, "IMPLEMENTATION")

	switch target.Layer {
	case "BUSINESS":
		if !foundArchDesc { snap.Warnings = append(snap.Warnings, "Business atom has no Architecture dependents") }
		if !foundImplDesc { snap.Warnings = append(snap.Warnings, "Business atom has no Implementation dependents") }
	case "ARCHITECTURE":
		if !foundImplDesc && len(e.SpecLinksForAtom(targetID)) == 0 {
			snap.Warnings = append(snap.Warnings, "Architecture atom has no Implementation dependents or direct @spec-link")
		}
		if !foundCustAnc { snap.Warnings = append(snap.Warnings, "Architecture atom has no Business origin") }
	case "IMPLEMENTATION":
		if !foundArchAnc { snap.Warnings = append(snap.Warnings, "Implementation atom has no Architecture origin") }
		if len(uniqueCodeForTargetOrDescendants) == 0 { snap.Warnings = append(snap.Warnings, "Implementation atom has no linked code") }
	}

	for f := range codeFiles {
		snap.GraphSlice.CodeLinks = append(snap.GraphSlice.CodeLinks, f)
	}
	sort.Strings(snap.GraphSlice.CodeLinks)
	for f := range testFiles {
		snap.GraphSlice.TestLinks = append(snap.GraphSlice.TestLinks, f)
	}
	sort.Strings(snap.GraphSlice.TestLinks)

	// totalPool/implementedCount only ever grow via the target-itself checks
	// below and the per-dependent loop further down -- it must NOT also be
	// seeded from len(Dependents), since that double-counts every dependent
	// that qualifies (IMPLEMENTATION, or ARCHITECTURE with a direct
	// @spec-link) as both a pool slot from the seed AND a pool slot from the
	// loop, halving ImplementationRate for a fully-covered chain.
	totalPool := 0
	implementedCount := 0
	testedCount := 0

	checkHealth := func(id string) (bool, bool) {
		impl := len(e.SpecLinksForAtom(id)) > 0
		test := len(e.TestLinksForAtom(id)) > 0
		return impl, test
	}

	if target.Layer == "IMPLEMENTATION" {
		totalPool++
		impl, test := checkHealth(targetID)
		if impl {
			implementedCount++
			if test { testedCount++ }
		}
	}

	if target.Layer == "ARCHITECTURE" && len(e.SpecLinksForAtom(targetID)) > 0 {
		totalPool++
		implementedCount++
		_, test := checkHealth(targetID)
		if test { testedCount++ }
	}

	for _, r := range dependents {
		id := e.refs.Text(r.Atom)
		impl, test := checkHealth(id)
		if r.Data.Layer == "IMPLEMENTATION" || (r.Data.Layer == "ARCHITECTURE" && impl) {
			totalPool++
			if impl {
				implementedCount++
				if test { testedCount++ }
			}
		}
	}

	snap.HealthSummary.AncestryComplete = ancestryComplete
	snap.HealthSummary.HasBusinessOrigin = foundCustAnc || target.Layer == "BUSINESS"
	if totalPool > 0 {
		snap.HealthSummary.ImplementationRate = float64(implementedCount) / float64(totalPool)
	}
	if implementedCount > 0 {
		snap.HealthSummary.TestCoverageRate = float64(testedCount) / float64(implementedCount)
	}

	snap.Metrics.TotalDependents = len(snap.GraphSlice.Dependents)
	snap.Metrics.ImplementedDependents = implementedCount
	snap.Metrics.TotalCodeFiles = len(codeFiles)
	snap.Metrics.TotalTests = len(testFiles)

	return snap, nil
}

// configuredMaxDepth returns the max traversal depth (in hops from the walk's
// starting atom) that WalkUp/WalkDown should honor, or 0 for "unlimited" --
// e.Config is nil for hand-built Explorers in tests, and a non-positive
// MaxDepth is treated the same as unconfigured rather than as "walk nothing".
func (e *Explorer) configuredMaxDepth() int {
	if e.Config == nil || e.Config.MaxDepth <= 0 {
		return 0
	}
	return e.Config.MaxDepth
}

// Reached is an atom met on a walk.
type Reached struct {
	Atom workspace.Atom
	Data *atom.AtomData
}

// WalkUp returns the ancestors of an atom, each once, and whether every parent
// met names an atom. A parent that can't be checked is passed over.
func (e *Explorer) WalkUp(start workspace.Atom) (ancestors []Reached, whole bool, err error) {
	return e.walk(start, func(a *atom.AtomData) []string { return a.Parents })
}

// WalkDown is WalkUp through the dependents.
func (e *Explorer) WalkDown(start workspace.Atom) (dependents []Reached, whole bool, err error) {
	return e.walk(start, func(a *atom.AtomData) []string { return a.Dependents })
}

func (e *Explorer) walk(start workspace.Atom, next func(*atom.AtomData) []string) ([]Reached, bool, error) {
	var reached []Reached
	whole := true
	seen := map[workspace.Atom]bool{start: true}
	maxDepth := e.configuredMaxDepth()

	var from func(a workspace.Atom, node *atom.AtomData, depth int) error
	from = func(a workspace.Atom, node *atom.AtomData, depth int) error {
		if maxDepth > 0 && depth == maxDepth {
			return nil
		}
		for _, ref := range next(node) {
			// A reference is read in the project of the atom that holds it.
			to, err := e.refs.Written(ref, a.Project)
			var unknown *workspace.Unknown
			switch {
			case errors.As(err, &unknown):
				whole = false
				continue
			case namesNone(err):
				continue
			case err != nil:
				return err
			}
			if seen[to] {
				continue
			}
			seen[to] = true
			data, err := e.data(to)
			if err != nil {
				whole = false
				continue
			}
			reached = append(reached, Reached{to, data})
			if err := from(to, data, depth+1); err != nil {
				return err
			}
		}
		return nil
	}

	node, err := e.data(start)
	if err != nil {
		return nil, false, err
	}
	err = from(start, node, 0)
	return reached, whole, err
}

// isLive reports whether an atom's status exists and is not DEPRECATED.
func isLive(node *atom.AtomData) bool {
	return atom.IsKnownStatus(node.Status) && !atom.IsDeprecated(node.Status)
}
