package atom

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const editAtom = `---
id: rule_session_expiry
human_name: "Session expiry"
type: RULE
layer: ARCHITECTURE
status: DRAFT
parents:
  - [[req_sessions]]
---

# Session expiry

## INTENT
Sessions end.

## THE RULE / LOGIC
The session expires after 15 minutes.
It costs $5 and uses ` + "`tokens`" + ` with "quotes".

- a 401 is returned
- a 401 is logged

## TECHNICAL INTERFACE
none

## EXPECTATION
Expired sessions get a 401.
`

// Several exact passages are replaced in one call and every other byte of
// the atom stays as it was; awkward characters go through untouched.
//
// @test-link [[service_atd_update_passages]]
func TestApplyEditsReplacesExactPassages(t *testing.T) {
	awkward := "after 30 minutes of \"inactivity\" ($HOME, `raw`, \\n stays two characters).\n### A sub-heading\n##not a heading\n\ttabbed 'single'"
	got, changes, err := ApplyEdits(editAtom, []Edit{
		{Old: "after 15 minutes.", New: awkward},
		{Old: "- a 401 is logged\n", New: ""},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(editAtom, "after 15 minutes.", awkward, 1)
	want = strings.Replace(want, "- a 401 is logged\n", "", 1)
	if got != want {
		t.Errorf("result differs from the two replacements alone:\n%s", got)
	}
	if len(changes) != 2 || changes[0].Line != 17 || changes[0].Section != "## THE RULE / LOGIC" {
		t.Errorf("changes = %+v", changes)
	}
	out := FormatChanges(changes)
	for _, s := range []string{"- The session expires after 15 minutes.", "+ The session expires after 30 minutes of \"inactivity\"", "+ ### A sub-heading", "- - a 401 is logged"} {
		if !strings.Contains(out, s) {
			t.Errorf("the shown change lacks %q:\n%s", s, out)
		}
	}

	// The parsed atom still has its four sections, and the lines that
	// start with ## are inside the logic.
	p := filepath.Join(t.TempDir(), "rule_session_expiry.atom.md")
	if err := os.WriteFile(p, []byte(got), 0644); err != nil {
		t.Fatal(err)
	}
	a, err := Parse(p)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(a.Logic, "### A sub-heading\n##not a heading\n\ttabbed 'single'") || strings.TrimSpace(a.Expectation) != "Expired sessions get a 401." {
		t.Errorf("sections after the edit: logic=%q expectation=%q", a.Logic, a.Expectation)
	}
}

// A passage that is missing or appears twice stops the whole call, and the
// message carries what is needed to correct it.
//
// @test-link [[rule_atd_update_passage_must_match_once]]
func TestApplyEditsRefusesAndShowsClosest(t *testing.T) {
	cases := map[string]struct {
		edits []Edit
		want  []string
	}{
		"twice": {[]Edit{{Old: "a 401", New: "a 403"}}, []string{"passage 1 of 1 appears 3 times", "line 20: - a 401 is returned", "line 27: Expired sessions get a 401."}},
		"typo": {[]Edit{{Old: "Expired sesions get a 402.", New: "x"}}, []string{"passage 1 of 1 not found", "27| Expired sessions get a 401.", "differs from yours from column 12"}},
		"spacing": {[]Edit{{Old: "It costs  $5 and uses\n`tokens`", New: "x"}}, []string{"different spacing or line breaks", "18| It costs $5"}},
		"frontmatter": {[]Edit{{Old: "type: RULE", New: "type: API"}}, []string{"it is in the frontmatter (line 4)", "--set"}},
		"nothing like it": {[]Edit{{Old: "zzzzzz qqqqqq", New: "x"}}, []string{"nothing in the atom resembles it"}},
		"one good one bad": {[]Edit{{Old: "Sessions end.", New: "Sessions stop."}, {Old: "not there at all, really", New: "x"}}, []string{"passage 2 of 2 not found"}},
		"overlap": {[]Edit{{Old: "The session expires", New: "A"}, {Old: "session expires after", New: "B"}}, []string{"overlap"}},
		"empty old": {[]Edit{{Old: "", New: "x"}}, []string{"the text to replace is empty"}},
		"no change": {[]Edit{{Old: "Sessions end.", New: "Sessions end."}}, []string{"identical"}},
		"new reserved heading": {[]Edit{{Old: "none", New: "none\n## EXPECTATION\nstray"}}, []string{"would add a line starting with '## EXPECTATION'"}},
		"heading removed": {[]Edit{{Old: "## TECHNICAL INTERFACE\n", New: ""}}, []string{"would remove the '## TECHNICAL INTERFACE' heading"}},
	}
	for name, c := range cases {
		got, _, err := ApplyEdits(editAtom, c.edits)
		if err == nil || got != "" {
			t.Errorf("%s: want a refusal and no result, got err=%v", name, err)
			continue
		}
		for _, w := range c.want {
			if !strings.Contains(err.Error(), w) {
				t.Errorf("%s: message lacks %q:\n%v", name, w, err)
			}
		}
	}

	// "all" replaces every occurrence; CRLF files keep their line ends.
	got, changes, err := ApplyEdits(editAtom, []Edit{{Old: "a 401", New: "a 403", All: true}})
	if err != nil || len(changes) != 3 || strings.Contains(got, "a 401") {
		t.Errorf("replace all: %v, %d changes", err, len(changes))
	}
	crlf := strings.ReplaceAll(editAtom, "\n", "\r\n")
	got, _, err = ApplyEdits(crlf, []Edit{{Old: "- a 401 is returned\n- a 401 is logged", New: "- one\n- two"}})
	if err != nil || got != strings.Replace(crlf, "- a 401 is returned\r\n- a 401 is logged", "- one\r\n- two", 1) {
		t.Errorf("CRLF atom: %v", err)
	}
}

// The script format takes text literally.
//
// @test-link [[service_atd_update_passages]]
func TestParseEditScript(t *testing.T) {
	edits, err := ParseEditScript("@@@ old\nline $1 `a`\n## x\n@@@ new\n\"b\" \\n\n\n@@@ old all\nfoo\n@@@ new\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(edits) != 2 || edits[0].Old != "line $1 `a`\n## x" || edits[0].New != "\"b\" \\n\n" || !edits[1].All || edits[1].Old != "foo" || edits[1].New != "" {
		t.Errorf("edits = %#v", edits)
	}
	for _, bad := range []string{"", "stray\n@@@ old\na\n@@@ new\nb\n", "@@@ old\na\n", "@@@ new\nb\n", "@@@ old\na\n@@@ old\nb\n@@@ new\nc\n"} {
		if _, err := ParseEditScript(bad); err == nil {
			t.Errorf("script %q must be refused", bad)
		}
	}
}

// Writing through EditFile: the id is confirmed, a failure leaves the file
// alone, and a STABLE BUSINESS atom still needs force.
//
// @test-link [[service_atd_update_passages]]
// @test-link [[rule_atd_update_passage_must_match_once]]
func TestEditFileKeepsGuardAndWritesNothingOnFailure(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "rule_session_expiry.atom.md")
	write := func(s string) {
		if err := os.WriteFile(path, []byte(s), 0644); err != nil {
			t.Fatal(err)
		}
	}
	read := func() string {
		b, _ := os.ReadFile(path)
		return string(b)
	}
	write(editAtom)
	if _, err := EditFile(path, []Edit{{Old: "Sessions end.", New: "Sessions stop."}, {Old: "absent passage", New: "x"}}, false); err == nil || !strings.Contains(err.Error(), "atom id=rule_session_expiry") {
		t.Errorf("want a refusal naming the atom, got %v", err)
	}
	if read() != editAtom {
		t.Errorf("a refused edit must leave the file byte for byte")
	}
	out, err := EditFile(path, []Edit{{Old: "Sessions end.", New: "Sessions stop."}}, false)
	if err != nil || !strings.HasPrefix(out, "Success: Updated atom id=rule_session_expiry (rule_session_expiry.atom.md) | 1 passage replaced") || !strings.Contains(out, "+ Sessions stop.") {
		t.Errorf("out=%q err=%v", out, err)
	}
	if read() != strings.Replace(editAtom, "Sessions end.", "Sessions stop.", 1) {
		t.Errorf("file after the edit differs by more than the passage")
	}
	// A level-two heading that is not one of the four is written as given,
	// and the caller is told how atd will read it.
	out, err = EditFile(path, []Edit{{Old: "none", New: "none\n## Notes\nmore"}}, false)
	if err != nil || !strings.Contains(out, "atd reads it as the start of another section") || !strings.Contains(read(), "none\n## Notes\nmore\n") {
		t.Errorf("other heading: out=%q err=%v", out, err)
	}

	stable := strings.Replace(strings.Replace(editAtom, "layer: ARCHITECTURE", "layer: BUSINESS", 1), "status: DRAFT", "status: STABLE", 1)
	write(stable)
	if _, err := EditFile(path, []Edit{{Old: "Sessions end.", New: "Sessions stop."}}, false); err == nil || !strings.Contains(err.Error(), "STABLE BUSINESS") {
		t.Errorf("the STABLE BUSINESS guard must apply, got %v", err)
	}
	if read() != stable {
		t.Errorf("the guard must leave the file alone")
	}
	if _, err := EditFile(path, []Edit{{Old: "Sessions end.", New: "Sessions stop."}}, true); err != nil {
		t.Errorf("force must pass the guard: %v", err)
	}
}

// A section flag whose text holds one of the four headings would open a
// second section of that name; it is refused and nothing is written.
//
// @test-link [[service_atd_update]]
func TestUpdateRefusesSectionTextWithReservedHeading(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "rule_session_expiry.atom.md")
	if err := os.WriteFile(path, []byte(editAtom), 0644); err != nil {
		t.Fatal(err)
	}
	_, err := Update(UpdateOptions{FilePath: path, Logic: "first\n## EXPECTATION\nstray"})
	if err == nil || !strings.Contains(err.Error(), "'## EXPECTATION'") {
		t.Errorf("want a refusal, got %v", err)
	}
	if b, _ := os.ReadFile(path); string(b) != editAtom {
		t.Errorf("a refused update must not write")
	}
}
