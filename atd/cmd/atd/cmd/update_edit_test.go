package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"atd-tools/pkg/testutil"
)

// One call to `atd update` replaces several passages of an atom, from
// --replace/--with pairs and from an --edit script together, and can set
// frontmatter in the same call; when any part is refused the atom is left
// byte for byte as it was.
//
// @test-link [[service_atd_update_passages]]
// @test-link [[rule_atd_update_passage_must_match_once]]
func TestUpdateReplacesPassages(t *testing.T) {
	sb := testutil.Sandbox(t, "fixture_project")
	matches, _ := filepath.Glob(filepath.Join(sb.DocsDir, "*", "rule_zzfix_untested.atom.md"))
	if len(matches) == 0 {
		matches, _ = filepath.Glob(filepath.Join(sb.DocsDir, "rule_zzfix_untested.atom.md"))
	}
	if len(matches) != 1 {
		t.Fatalf("fixture atom not found: %v", matches)
	}
	path := matches[0]
	original := readFile(t, path)
	a := "## INTENT\n"
	i := strings.Index(original, a)
	if i < 0 {
		t.Fatalf("fixture atom has no INTENT section:\n%s", original)
	}
	intentLine := strings.SplitN(original[i+len(a):], "\n", 2)[0]
	if intentLine == "" {
		t.Fatalf("fixture atom's intent is empty")
	}

	if _, err := collectEdits([]string{"a", "b"}, []string{"c"}, ""); err == nil || !strings.Contains(err.Error(), "go in pairs") {
		t.Errorf("unpaired --replace/--with must be refused, got %v", err)
	}
	script := filepath.Join(t.TempDir(), "edits")
	writeFile(t, script, "@@@ old\n"+intentLine+"\n@@@ new\nIt costs $5, says \"hi\" and runs `x`.\n")
	edits, err := collectEdits(nil, nil, script)
	if err != nil || len(edits) != 1 {
		t.Fatalf("collectEdits: %v %v", edits, err)
	}

	// A refused --set undoes the passages too.
	res := sb.Run(func() (string, error) { return runEdit(path, edits, []string{"status=NOT_A_STATUS"}, false) })
	if res.Err == nil || !strings.Contains(res.Err.Error(), "the passages were not replaced either") {
		t.Fatalf("a refused --set must refuse the whole call, got %v", res.Err)
	}
	if readFile(t, path) != original {
		t.Errorf("a refused call must leave the atom as it was:\n%s", readFile(t, path))
	}

	res = sb.Run(func() (string, error) { return runEdit(path, edits, []string{"priority=4"}, false) })
	if res.Err != nil {
		t.Fatalf("runEdit: %v", res.Err)
	}
	for _, want := range []string{"Success: Updated atom id=rule_zzfix_untested", "1 passage replaced", "- " + intentLine, "+ It costs $5, says \"hi\" and runs `x`."} {
		if !strings.Contains(res.Output, want) {
			t.Errorf("output lacks %q:\n%s", want, res.Output)
		}
	}
	got := readFile(t, path)
	if !strings.Contains(got, "\nIt costs $5, says \"hi\" and runs `x`.\n") || !strings.Contains(got, "priority: 4") {
		t.Errorf("atom after the call:\n%s", got)
	}
	_ = os.Remove(script)
}
