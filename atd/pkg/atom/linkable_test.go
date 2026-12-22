package atom

import "testing"

// Requirement-level atoms are never linked from code; every other type,
// business rules included, is.
//
// @test-link [[rule_atd_business_atoms_not_code_linked]]
func TestIsCodeLinkable(t *testing.T) {
	for _, typ := range []string{"REQUIREMENT", "USER_STORY", "USECASE", "WORKFLOW", "VISION", "CONTRACT", "requirement"} {
		if IsCodeLinkable(typ) {
			t.Errorf("%s must not be linkable from code", typ)
		}
	}
	for _, typ := range []string{"RULE", "MECHANIC", "API", "ENTITY", "UI", "MODULE", "SERVICE", "SPECIFICATION", "DOMAIN", ""} {
		if !IsCodeLinkable(typ) {
			t.Errorf("%q must be linkable from code", typ)
		}
	}
}
