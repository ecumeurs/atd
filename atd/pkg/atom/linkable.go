package atom

import "strings"

// IsCodeLinkable reports whether atoms of this type are linked from code
// and unit tests. REQUIREMENT, USER_STORY (and its synonyms USECASE and
// WORKFLOW), VISION and CONTRACT atoms state what the product must do at a
// level no single declaration implements: they are never linked from code,
// so such an atom is never "missing its implementation". End-to-end tests
// are the one place allowed to link them.
//
// @spec-link [[rule_atd_business_atoms_not_code_linked]]
func IsCodeLinkable(atomType string) bool {
	switch strings.ToUpper(strings.TrimSpace(atomType)) {
	case "REQUIREMENT", "USER_STORY", "USECASE", "WORKFLOW", "VISION", "CONTRACT":
		return false
	}
	return true
}
