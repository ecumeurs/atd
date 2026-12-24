package exploration

import (
	"errors"
	"fmt"
	"sort"

	"atd-tools/pkg/atom"
	"atd-tools/pkg/links"
	"atd-tools/pkg/workspace"
)

// Codes of the link problems atd finds on its own.
const (
	ProblemUnknownAtom = "unknown-atom"      // the tag names an atom that does not exist
	ProblemFileWide    = "file-wide"         // the tag is attached to no declaration
	ProblemTypeNotCode = "type-not-linkable" // the atom's type is never linked from code or unit tests
	ProblemUnsure      = "placement-unknown" // the file could not be read reliably
)

// LinkProblem is one tag that is wrong or misplaced.
type LinkProblem struct {
	Code   string    `json:"code"`
	Tag    links.Tag `json:"tag"`
	AtomID string    `json:"atom_id,omitempty"` // resolved id, "" for an unknown atom
	Detail string    `json:"detail"`
}

func (p LinkProblem) String() string {
	return fmt.Sprintf("%s:%d @%s-link [[%s]]: %s", p.Tag.File, p.Tag.Line, p.Tag.Kind, p.Tag.ID, p.Detail)
}

// LinkProblems lists every tag of the loaded project that names no atom,
// is attached to no declaration, links an atom type that code never links,
// or sits in a file whose structure could not be read. Sorted by file and
// line.
//
// @spec-link [[service_atd_links]]
func (e *Explorer) LinkProblems() []LinkProblem {
	var out []LinkProblem
	for _, t := range e.Unresolved {
		out = append(out, LinkProblem{Code: ProblemUnknownAtom, Tag: t, Detail: e.whyUnknown(t.ID)})
	}
	placement := func(t links.Tag, atomID string, e2e bool) {
		switch t.Scope {
		case links.ScopeFile:
			out = append(out, LinkProblem{Code: ProblemFileWide, Tag: t, AtomID: atomID, Detail: "file-wide tag: " + t.Note})
		case links.ScopeUnknown:
			out = append(out, LinkProblem{Code: ProblemUnsure, Tag: t, AtomID: atomID, Detail: t.Note})
		}
		if node, err := e.ResolveAtom(atomID); err == nil && !atom.IsCodeLinkable(node.Type) && !e2e {
			out = append(out, LinkProblem{Code: ProblemTypeNotCode, Tag: t, AtomID: atomID,
				Detail: fmt.Sprintf("%s atoms are linked from end-to-end tests only, never from code or unit tests", node.Type)})
		}
	}
	for _, sl := range e.SpecLinks {
		placement(sl.Tag, sl.AtomID, sl.E2E)
	}
	for _, tl := range e.TestLinks {
		placement(tl.Tag, tl.AtomID, tl.E2E)
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Tag.File != b.Tag.File {
			return a.Tag.File < b.Tag.File
		}
		if a.Tag.Line != b.Tag.Line {
			return a.Tag.Line < b.Tag.Line
		}
		return a.Code < b.Code
	})
	return out
}

// whyUnknown says why a tag names no atom, and what it may mean.
func (e *Explorer) whyUnknown(ref string) string {
	_, err := e.ResolveAtom(ref)
	var unknown *workspace.Unknown
	if !errors.As(err, &unknown) {
		return "the atom's file can't be read"
	}
	why := "no atom has this id"
	if unknown.Unlisted != "" {
		why = fmt.Sprintf("the workspace lists no project '%s'", unknown.Unlisted)
	}
	return why + unknown.DidYouMean("[[", "]]")
}

// closestAtomID returns the known atom id nearest to id by edit distance,
// or "" when nothing is close enough to be a likely typo.
func (e *Explorer) closestAtomID(id string) string {
	// bestD starts one past the furthest distance still taken for a typo.
	best, bestD := "", len(id)/5+2
	for known := range e.Graph.Atoms {
		d := editDistance(id, known, bestD+1)
		if d < bestD || (d == bestD && best != "" && known < best) {
			best, bestD = known, d
		}
	}
	return best
}

// editDistance is the Levenshtein distance between a and b, cut short at
// limit (any result >= limit just means "too far").
func editDistance(a, b string, limit int) int {
	if d := len(a) - len(b); d >= limit || -d >= limit {
		return limit
	}
	prev := make([]int, len(b)+1)
	cur := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur[0] = i
		rowMin := cur[0]
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
			if cur[j] < rowMin {
				rowMin = cur[j]
			}
		}
		if rowMin >= limit {
			return limit
		}
		prev, cur = cur, prev
	}
	return prev[len(b)]
}
