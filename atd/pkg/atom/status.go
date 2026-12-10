package atom

import (
	"fmt"
	"strings"
)

// Atom status values (ATD.md §1.2 field table, §1.6 Status Transitions).
// A retired atom is DEPRECATED for one commit, then its file is deleted.
const (
	StatusDraft      = "DRAFT"
	StatusReview     = "REVIEW"
	StatusStable     = "STABLE"
	StatusDeprecated = "DEPRECATED"
)

// KnownStatuses lists every legal status in lifecycle order.
var KnownStatuses = []string{StatusDraft, StatusReview, StatusStable, StatusDeprecated}

// NormalizeStatus trims and upper-cases a status value, the way lint and the
// update guard compare it.
func NormalizeStatus(s string) string {
	return strings.ToUpper(strings.TrimSpace(s))
}

// IsKnownStatus reports whether s names a legal status, case-insensitively.
// @spec-link [[specification_atd_atom_retirement]]
func IsKnownStatus(s string) bool {
	n := NormalizeStatus(s)
	for _, k := range KnownStatuses {
		if n == k {
			return true
		}
	}
	return false
}

// IsDeprecated reports whether s is the DEPRECATED status, case-insensitively.
// @spec-link [[specification_atd_atom_retirement]]
func IsDeprecated(s string) bool {
	return NormalizeStatus(s) == StatusDeprecated
}

// FileIsDeprecated reports whether the atom file at path declares
// status DEPRECATED. An unreadable file is reported as not deprecated.
func FileIsDeprecated(path string) bool {
	a, err := Parse(path)
	if err != nil {
		return false
	}
	return IsDeprecated(a.Status)
}

// SupersessionLookup returns the status and superseded_by of an atom id, and
// false when no such atom exists.
type SupersessionLookup func(id string) (status, supersededBy string, ok bool)

// ResolveSuccessor follows the superseded_by chain starting at the atom start
// names and returns the first live (non-DEPRECATED) atom id on it. It errors
// when a link names a missing atom, when the chain loops, or when it ends at a
// DEPRECATED atom that names no successor. A hop into another project
// ("project:id") ends the walk and is returned as is, for the caller to
// resolve.
// @spec-link [[specification_atd_atom_retirement]]
func ResolveSuccessor(start string, lookup SupersessionLookup) (string, error) {
	seen := map[string]bool{}
	id := strings.TrimSpace(strings.Trim(strings.TrimSpace(start), "[]"))
	for {
		if strings.Contains(id, ":") {
			return id, nil
		}
		if seen[id] {
			return "", fmt.Errorf("superseded_by cycle through [[%s]]", id)
		}
		seen[id] = true
		status, next, ok := lookup(id)
		if !ok {
			return "", fmt.Errorf("superseded_by names a missing atom: [[%s]]", id)
		}
		if !IsDeprecated(status) {
			return id, nil
		}
		if strings.TrimSpace(next) == "" {
			return "", fmt.Errorf("superseded_by chain ends at DEPRECATED atom [[%s]], which names no successor", id)
		}
		id = strings.TrimSpace(strings.Trim(strings.TrimSpace(next), "[]"))
	}
}
