package links

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// RuleOnlyDecl is the one rule by which a file-wide tag gets a proposed
// declaration: the file declares a single thing.
const RuleOnlyDecl = "only-declaration"

// Proposal says where a file-wide tag could go. Targets is empty when atd
// is not sure: the tag then stays where it is and a person or an agent
// decides.
type Proposal struct {
	Tag     Tag      `json:"tag"`
	Rule    string   `json:"rule,omitempty"`
	Targets []string `json:"targets,omitempty"` // declaration names
	// Lines are the start lines of the targets, in the same order.
	Lines []int `json:"lines,omitempty"`
	// Reason says why there is no proposal.
	Reason string `json:"reason,omitempty"`
}


// movable lists the declarations a tag can be moved onto: named ones that
// are not nested inside another named non-container declaration.
func movable(fs *FileScan) []int {
	var out []int
	for i, d := range fs.Decls {
		if d.Named && !d.Skip && d.Kind != "sfc-block" && !strings.HasSuffix(d.Kind, "-group") {
			out = append(out, i)
		}
	}
	return out
}

// Propose works out where the file-wide tag t of fs belongs, from the file
// alone. It only answers when the answer does not rest on judgment: the
// file has a single declaration (for a @test-link, a single test), so the
// tag can only mean it. Anything else is left without a target.
//
// Matching identifiers in the atom's text against the file's declarations
// was tried and removed: on 20 tags placed by a person it proposed three
// times and was wrong three times, because an atom names the methods of an
// interface where the person tags the type that implements it.
func Propose(fs *FileScan, t Tag) Proposal {
	p := Proposal{Tag: t}
	if fs.Unsure != "" {
		p.Reason = "the file's declarations could not be read: " + fs.Unsure
		return p
	}
	cands := movable(fs)
	if t.Kind == "test" {
		var tests []int
		for _, i := range cands {
			if fs.Decls[i].Kind == "test" {
				tests = append(tests, i)
			}
		}
		if len(tests) > 0 {
			cands = tests
		}
	}
	switch len(cands) {
	case 0:
		p.Reason = "the file has no declaration to carry the tag"
		return p
	case 1:
		d := fs.Decls[cands[0]]
		p.Rule, p.Targets, p.Lines = RuleOnlyDecl, []string{d.Name}, []int{d.Start}
		return p
	}
	p.Reason = fmt.Sprintf("%d declarations: which ones is a judgment atd does not make", len(cands))
	return p
}

var soleTagLine = regexp.MustCompile(`^\s*(//+|#+|--+|;+|%+|/\*+|\*|<!--)?\s*@(spec|test)-link\s+\[?\[?[a-zA-Z0-9_\-\.\:]+\]?\]?\s*(\*/|-->)?\s*$`)

// Move rewrites content so that the tag t (file-wide today) sits on each
// declaration named in targets instead. Nothing is returned unless a fresh
// scan shows the tag on every target and gone from where it was.
func Move(rel string, content []byte, t Tag, targets []string, opts Options) ([]byte, error) {
	fs := ScanFile(rel, content, opts)
	if fs.Unsure != "" {
		return nil, fmt.Errorf("cannot move tags in %s: %s", rel, fs.Unsure)
	}
	lines := strings.Split(string(content), "\n")
	if t.Line < 1 || t.Line > len(lines) || !strings.Contains(lines[t.Line-1], "-link") || !strings.Contains(lines[t.Line-1], t.ID) {
		return nil, fmt.Errorf("%s:%d no longer holds the tag for [[%s]]", rel, t.Line, t.ID)
	}
	type edit struct {
		line   int // insert above this line, or the line to drop
		insert string
	}
	var edits []edit
	seen := map[int]bool{}
	for _, name := range targets {
		i, err := FindDecl(fs, name)
		if err != nil {
			return nil, err
		}
		if seen[i] {
			continue
		}
		seen[i] = true
		has := false
		for _, o := range fs.Tags {
			has = has || (o.Decl == i && o.Kind == t.Kind && o.ID == t.ID)
		}
		if has {
			continue
		}
		at := fs.Decls[i].Start
		target := lines[at-1]
		indent := target[:len(target)-len(strings.TrimLeft(target, " \t"))]
		lead, trail := commentFor(fs, content, at)
		text := fmt.Sprintf("%s%s @%s-link [[%s]]", indent, lead, t.Kind, t.ID)
		if trail != "" {
			text += " " + trail
		}
		edits = append(edits, edit{line: at, insert: text})
	}
	if len(seen) == 0 {
		return nil, fmt.Errorf("no target declaration given for [[%s]] in %s", t.ID, rel)
	}
	edits = append(edits, edit{line: t.Line})
	sort.SliceStable(edits, func(i, j int) bool { return edits[i].line > edits[j].line })
	for _, e := range edits {
		if e.insert != "" {
			lines = append(lines[:e.line-1], append([]string{e.insert}, lines[e.line-1:]...)...)
			continue
		}
		old := lines[e.line-1]
		if soleTagLine.MatchString(old) {
			lines = append(lines[:e.line-1], lines[e.line:]...)
			continue
		}
		re := regexp.MustCompile(`\s*@` + t.Kind + `-link\s+\[?\[?` + regexp.QuoteMeta(t.ID) + `\]?\]?`)
		lines[e.line-1] = re.ReplaceAllString(old, "")
	}
	out := []byte(strings.Join(lines, "\n"))

	after := ScanFile(rel, out, opts)
	on := map[string]bool{}
	for _, o := range after.Tags {
		if o.Kind != t.Kind || o.ID != t.ID {
			continue
		}
		if o.Scope == ScopeFile || o.Scope == ScopeUnknown {
			return nil, fmt.Errorf("moving [[%s]] in %s would still leave it file-wide; nothing written", t.ID, rel)
		}
		on[o.DeclName] = true
	}
	for i := range seen {
		if !on[fs.Decls[i].Name] {
			return nil, fmt.Errorf("moving [[%s]] onto %s in %s did not read back as attached there; nothing written", t.ID, fs.Decls[i].Name, rel)
		}
	}
	return out, nil
}
