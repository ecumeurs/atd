package cmd

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"atd-tools/pkg/atom"
	"atd-tools/pkg/testutil"
)

func TestUpdateNewFile(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "new_atom.atom.md")

	// Create new file via atom.Update
	_, err := atom.Update(atom.UpdateOptions{
		FilePath:    filePath,
		SetArgs:     []string{"type=SERVICE", "human_name=Test Service", "id=test_service"},
		Intent:      "Test Intent",
		Logic:       "Test Logic",
		Interface:   "Test Interface",
		Expectation: "Test Expectation",
	})
	if err != nil {
		t.Fatalf("atom.Update failed: %v", err)
	}

	// Verify target file exists (it should be renamed based on ID)
	targetPath := filepath.Join(tmpDir, "service_test_service.atom.md")
	content, err := os.ReadFile(targetPath)
	if err != nil {
		t.Fatalf("Target file not found: %v", err)
	}

	strContent := string(content)
	if !strings.Contains(strContent, "id: service_test_service") {
		t.Errorf("Expected id: service_test_service, got:\n%s", strContent)
	}
	if !strings.Contains(strContent, "type: SERVICE") {
		t.Errorf("Expected type: SERVICE, got:\n%s", strContent)
	}
	if !strings.Contains(strContent, "status: DRAFT") {
		t.Errorf("Expected status: DRAFT, got:\n%s", strContent)
	}
	if !strings.Contains(strContent, "version: 1.0") {
		t.Errorf("Expected version: 1.0, got:\n%s", strContent)
	}
	if !strings.Contains(strContent, "parents: []") {
		t.Errorf("Expected parents: [], got:\n%s", strContent)
	}
	if !strings.Contains(strContent, "## EXPECTATION\nTest Expectation") {
		t.Errorf("Expected EXPECTATION section, got:\n%s", strContent)
	}

	// Test newline injection
	_, err = atom.Update(atom.UpdateOptions{FilePath: targetPath, Intent: "Line1\\nLine2"})
	content, _ = os.ReadFile(targetPath)
	if !strings.Contains(string(content), "Line1\nLine2") {
		t.Errorf("Expected actual newline, got:\n%s", string(content))
	}
}

func TestUpdateNamingConvention(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "temp.atom.md")
	err := os.WriteFile(filePath, []byte("---\nid: old_id\ntype: MODULE\n---\n"), 0644)
	if err != nil {
		t.Fatal(err)
	}

	// Update with new ID that doesn't follow convention
	_, err = atom.Update(atom.UpdateOptions{FilePath: filePath, SetArgs: []string{"id=my_new_module"}})
	if err != nil {
		t.Fatal(err)
	}

	targetPath := filepath.Join(tmpDir, "module_my_new_module.atom.md")
	content, err := os.ReadFile(targetPath)
	if err != nil {
		t.Errorf("Expected renamed file %s not found", targetPath)
	} else if !strings.Contains(string(content), "id: module_my_new_module") {
		t.Errorf("Expected id: module_my_new_module, got:\n%s", string(content))
	}
}

func TestUpdateLinks(t *testing.T) {
	tmpDir := t.TempDir()
	
	// Create a file that references another
	refPath := filepath.Join(tmpDir, "ref.atom.md")
	refContent := "---\nid: ref_atom\nparents: \n  - [[module_my_new_module]]\n---\nSee [[module_my_new_module]] for details."
	os.WriteFile(refPath, []byte(refContent), 0644)

	// Create the atom to be renamed
	atomPath := filepath.Join(tmpDir, "atom.atom.md")
	atomContent := "---\nid: module_my_new_module\ntype: RULE\n---\n"
	os.WriteFile(atomPath, []byte(atomContent), 0644)

	numUpdates := atom.UpdateLinks(tmpDir, "module_my_new_module", "new_id")
	if numUpdates != 1 {
		t.Errorf("Expected 1 file updated, got %d", numUpdates)
	}

	updatedRef, _ := os.ReadFile(refPath)
	if !strings.Contains(string(updatedRef), "[[new_id]]") {
		t.Errorf("Link not updated in ref file:\n%s", string(updatedRef))
	}
	if strings.Contains(string(updatedRef), "[[module_my_new_module]]") {
		t.Error("Old link still present in ref file")
	}
}

// @test-link [[service_atd_update]]
func TestUpdateFilterChangesEveryMatch(t *testing.T) {
	t.Parallel()
	sb := testutil.Sandbox(t, "fixture_project")
	before := map[string]string{}
	files, err := filepath.Glob(filepath.Join(sb.DocsDir, "*.atom.md"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no fixture atoms: %v", err)
	}
	for _, f := range files {
		before[filepath.Base(f)] = readTestFile(t, f)
	}

	// Two of the fixture's atoms are DRAFT; one atom is a STABLE API.
	out := atdOK(t, sb.Root, "update", "--filter", "status=DRAFT", "--set", "priority=1")
	wantLine(t, out, "Batch complete: 2 updated, 0 errors out of 2 matching atoms.")
	out = atdOK(t, sb.Root, "update", "--filter", "status=STABLE,type=API", "--set", "priority=1")
	wantLine(t, out, "Batch complete: 1 updated, 0 errors out of 1 matching atoms.")

	var changed []string
	for _, f := range files {
		name := filepath.Base(f)
		if readTestFile(t, f) != before[name] {
			changed = append(changed, name)
		}
	}
	want := []string{"api_zzfix_beta.atom.md", "req_zzfix_draft.atom.md", "req_zzfix_tech_debt_backlog.atom.md"}
	if !slices.Equal(changed, want) {
		t.Fatalf("changed %q, want %q", changed, want)
	}
	for _, name := range want {
		a, err := atom.Parse(filepath.Join(sb.DocsDir, name))
		if err != nil {
			t.Fatal(err)
		}
		if a.Priority != "1" || a.Status == "" {
			t.Errorf("%s: priority %q, status %q", name, a.Priority, a.Status)
		}
	}

	wantLine(t, atdOK(t, sb.Root, "update", "--filter", "status=REVIEW", "--set", "priority=1"), "No atoms matched")
	wantExit(t, atdCmd(t, sb.Root, "update", "--filter", "status", "--set", "priority=1"), 1, "key=value")
}

// @test-link [[service_atd_update]]
func TestUpdateSetKeepsACommaInsideBrackets(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		set  []string
		want []string
	}{
		"list":          {[]string{"tags=[a, b]"}, []string{"tags: [a, b]", "priority: 5"}},
		"then_a_field":  {[]string{"tags=[a, b],priority=1"}, []string{"tags: [a, b]", "priority: 1"}},
		"two_flags":     {[]string{"tags=[a,b]", "priority=2,version=3.0"}, []string{"tags: [a,b]", "priority: 2", "version: 3.0"}},
		"quoted_items":  {[]string{`tags=["a", "b"]`}, []string{`tags: ["a", "b"]`}},
		"quoted_field":  {[]string{`"human_name=A, ""B""",priority=4`}, []string{`human_name: A, "B"`, "priority: 4"}},
		"open_bracket":  {[]string{"human_name=a [,priority=3"}, []string{"human_name: a [", "priority: 3"}},
		"close_bracket": {[]string{"human_name=a],priority=3"}, []string{"human_name: a]", "priority: 3"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			writeTestFile(t, root, ".atd", `{"docs_path":"docs/"}`)
			writeTestFile(t, root, "docs/rule_x.atom.md", "---\nid: rule_x\ntype: RULE\nstatus: DRAFT\npriority: 5\ntags: []\n---\n")

			args := []string{"update", "--file", "docs/rule_x.atom.md"}
			for _, s := range c.set {
				args = append(args, "--set", s)
			}
			atdOK(t, root, args...)

			got := strings.Split(readTestFile(t, filepath.Join(root, "docs/rule_x.atom.md")), "\n")
			for _, line := range c.want {
				if !slices.Contains(got, line) {
					t.Errorf("no line %q in:\n%s", line, strings.Join(got, "\n"))
				}
			}
		})
	}
}

func TestUpdateSetRefusesAnUnendedQuote(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	const before = "---\nid: rule_x\ntype: RULE\nstatus: DRAFT\n---\n"
	writeTestFile(t, root, "docs/rule_x.atom.md", before)
	for _, bad := range []string{`"priority=1`, `"priority=1"x`} {
		wantExit(t, atdCmd(t, root, "update", "--file", "docs/rule_x.atom.md", "--set", bad), 1, "quote")
	}
	if got := readTestFile(t, filepath.Join(root, "docs/rule_x.atom.md")); got != before {
		t.Errorf("a refused update changed the file:\n%s", got)
	}
}
