// Package links reads @spec-link / @test-link tags out of source files and
// works out, for each tag, which declaration it belongs to.
//
// A tag belongs to a declaration when its comment sits directly above the
// declaration (no blank line between), trails the declaration's first line,
// or lies inside the declaration's body. In a language without declarations
// (YAML, a Dockerfile) it belongs to the line or block that follows the
// comment. A tag that is attached to nothing is "file" scope: the legacy
// file-wide placement, which is reported and never guessed away. When the
// file's structure could not be read reliably the scope is "unknown".
//
// Everything here is deterministic and offline: Go uses the standard
// library's parser, every other language a small lexer plus line rules.
package links

import (
	"bytes"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Scope says what a tag is attached to.
const (
	ScopeDecl    = "decl"    // a named declaration (function, type, test, ...)
	ScopeBlock   = "block"   // an unnamed statement or a block of lines
	ScopeLine    = "line"    // the single line the tag trails
	ScopeFile    = "file"    // attached to nothing: a file-wide tag
	ScopeUnknown = "unknown" // the file could not be read reliably
)

// How a tag was attached.
const (
	HowAbove    = "above"     // comment directly above the declaration
	HowInside   = "inside"    // comment inside the declaration's body
	HowTrailing = "trailing"  // comment at the end of a code line
	HowSoleTest = "sole-test" // top of an end-to-end file holding one test
)

// Decl is one declaration (or anchorable statement) of a source file.
type Decl struct {
	Name  string `json:"name"`
	Kind  string `json:"kind"`  // func, method, type, var, const, class, test, suite, macro, statement, ...
	Start int    `json:"start"` // first line, including decorators (1-based)
	End   int    `json:"end"`   // last line, inclusive
	// Named is false for statements and blocks that only have a text
	// excerpt as a name; tags on them get ScopeBlock.
	Named bool `json:"named"`
	// Container is true when the declaration's body holds declarations of
	// its own (a class, a test suite, a const group).
	Container bool `json:"container,omitempty"`
	// Skip marks lines that are never an anchor (imports, package clauses,
	// includes). A comment above them is not attached to anything.
	Skip   bool `json:"-"`
	Parent int  `json:"-"` // index into FileScan.Decls, -1 at top level
}

// Tag is one @spec-link or @test-link occurrence.
type Tag struct {
	Kind string `json:"kind"` // "spec" or "test"
	ID   string `json:"id"`   // as written, e.g. "rule_x" or "proj:rule_x"
	// Bare is true for the older bracket-less spelling "@spec-link id".
	Bare  bool   `json:"bare,omitempty"`
	File  string `json:"file"`
	Line  int    `json:"line"`
	Scope string `json:"scope"`
	How   string `json:"how,omitempty"`
	// Decl is the index into FileScan.Decls of the anchor, -1 if none.
	Decl int `json:"-"`
	// DeclName, DeclKind, Start and End copy the anchor so a Tag can be
	// used on its own. For ScopeFile they are empty/zero.
	DeclName string `json:"decl,omitempty"`
	DeclKind string `json:"decl_kind,omitempty"`
	Start    int    `json:"start,omitempty"`
	End      int    `json:"end,omitempty"`
	// Note explains a ScopeFile or ScopeUnknown result in plain words.
	Note string `json:"note,omitempty"`
}

// Where renders the anchor for people: "func Foo", "block: RUN make", ...
func (t Tag) Where() string {
	switch t.Scope {
	case ScopeDecl:
		return t.DeclName
	case ScopeBlock:
		return "block: " + t.DeclName
	case ScopeLine:
		return "line"
	case ScopeUnknown:
		return "unknown placement"
	}
	return "FILE-WIDE"
}

// FileScan is the result of reading one file.
type FileScan struct {
	File   string `json:"file"`
	Lang   string `json:"lang"`
	IsTest bool   `json:"is_test"`
	IsE2E  bool   `json:"is_e2e"`
	Decls  []Decl `json:"decls"`
	Tags   []Tag  `json:"tags"`
	// Unsure is non-empty when the structure could not be read reliably
	// (unbalanced braces, a syntax error); it holds the reason.
	Unsure string `json:"unsure,omitempty"`
}

// tagRegex accepts the forms in use: "@spec-link [[id]]", "[[project:id]]",
// and the older bracket-less "@spec-link id".
var tagRegex = regexp.MustCompile(`(^|.)@(spec|test)-link\s+(\[?\[?)([a-zA-Z0-9_\-\.\:]+)\]?\]?`)

// findTags returns the tags written in a piece of comment text. A tag in
// quotes or backticks is a quotation of the syntax, not a tag.
func findTags(text string) []rawTag {
	var out []rawTag
	for _, m := range tagRegex.FindAllStringSubmatch(text, -1) {
		if m[1] == `"` || m[1] == "'" || m[1] == "`" {
			continue
		}
		out = append(out, rawTag{kind: m[2], id: m[4], bare: m[3] != "[["})
	}
	return out
}

// HasTags is the cheap pre-filter: false means ScanFile would find no tag.
func HasTags(content []byte) bool {
	return bytes.Contains(content, []byte("@spec-link")) || bytes.Contains(content, []byte("@test-link"))
}

// rawTag is a tag found in a comment, before it is attached.
type rawTag struct {
	kind, id string
	// bare: written without [[ ]]. Such a tag only counts when it names an
	// existing atom; otherwise it is prose that mentions the syntax.
	bare     bool
	line     int
	trailing bool // code precedes the comment on its line
	// blockStart and blockEnd are the first and last line of the run of
	// comment lines the tag is in.
	blockStart, blockEnd int
	// docstring: the comment documents the declaration it is inside, so
	// it never attaches to the code below it.
	docstring bool
	// blockOnly: the tag sits in a part of the file without declarations
	// (a Vue template), where it belongs to the block below it.
	blockOnly bool
}

// Options tunes a scan.
type Options struct {
	// E2EPatterns are extra path patterns (filepath.Match against the whole
	// slash path, or a bare directory/file name segment) that mark a file
	// as an end-to-end test.
	E2EPatterns []string
}

// ScanFile reads one file. rel is its project-relative slash path; it picks
// the language and is copied into every Tag.
func ScanFile(rel string, content []byte, opts Options) *FileScan {
	rel = filepath.ToSlash(rel)
	lg := languageFor(rel, content)
	fs := &FileScan{File: rel, Lang: lg.name}
	fs.IsTest = IsTestPath(rel)
	fs.IsE2E = isE2E(rel, content, opts.E2EPatterns)
	if fs.IsE2E {
		fs.IsTest = true
	}

	src := string(content)
	var raws []rawTag
	switch lg.family {
	case famGo:
		fs.Decls, raws, fs.Unsure = scanGo(rel, content)
	case famVue:
		fs.Decls, raws, fs.Unsure = scanVue(src)
	case famBrace:
		lx := lex(src, lg)
		fs.Decls, fs.Unsure = braceDecls(lx, lg, 0, len(lx.code))
		raws = lx.tags()
	case famPython:
		lx := lex(src, lg)
		fs.Decls = pythonDecls(lx)
		raws = lx.tags()
	case famSQL:
		lx := lex(src, lg)
		fs.Decls = sqlDecls(lx)
		raws = lx.tags()
	case famShell:
		lx := lexLines(src, lg)
		fs.Decls = shellDecls(lx)
		raws = lx.tags()
	default:
		lx := lexLines(src, lg)
		raws = lx.tags()
	}
	sortDecls(fs)
	lines := strings.Split(src, "\n")
	blockOnly := lg.family == famBlock || lg.family == famShell || lg.family == famSQL
	for _, r := range raws {
		fs.Tags = append(fs.Tags, attach(fs, r, lines, lg, blockOnly))
	}
	soleTest(fs)
	sort.SliceStable(fs.Tags, func(i, j int) bool { return fs.Tags[i].Line < fs.Tags[j].Line })
	return fs
}

// sortDecls orders declarations by position (outer before inner) and
// recomputes Parent links from containment.
func sortDecls(fs *FileScan) {
	d := fs.Decls
	sort.SliceStable(d, func(i, j int) bool {
		if d[i].Start != d[j].Start {
			return d[i].Start < d[j].Start
		}
		return d[i].End > d[j].End
	})
	var stack []int
	for i := range d {
		for len(stack) > 0 && d[stack[len(stack)-1]].End < d[i].Start {
			stack = stack[:len(stack)-1]
		}
		d[i].Parent = -1
		if len(stack) > 0 {
			d[i].Parent = stack[len(stack)-1]
		}
		stack = append(stack, i)
	}
}

// innermost returns the index of the smallest non-skip declaration that
// contains line, or -1.
func innermost(fs *FileScan, line int) int {
	best := -1
	for i, d := range fs.Decls {
		if d.Skip || d.Kind == "sfc-block" {
			continue
		}
		if d.Start <= line && line <= d.End {
			if best == -1 || (d.End-d.Start) <= (fs.Decls[best].End-fs.Decls[best].Start) {
				best = i
			}
		}
	}
	return best
}

// startingAt returns the outermost declaration (skip ones included) whose
// first line is line, or -1.
func startingAt(fs *FileScan, line int) int {
	for i, d := range fs.Decls {
		if d.Start == line {
			return i
		}
	}
	return -1
}

func anchor(fs *FileScan, t Tag, idx int, how string) Tag {
	d := fs.Decls[idx]
	t.Decl = idx
	t.How = how
	t.DeclName, t.DeclKind, t.Start, t.End = d.Name, d.Kind, d.Start, d.End
	t.Scope = ScopeDecl
	if !d.Named {
		t.Scope = ScopeBlock
	}
	return t
}

// attach decides what a tag belongs to.
func attach(fs *FileScan, r rawTag, lines []string, lg *language, blockOnly bool) Tag {
	t := Tag{Kind: r.kind, ID: r.id, Bare: r.bare, File: fs.File, Line: r.line, Decl: -1, Scope: ScopeFile}
	if fs.Unsure != "" {
		t.Scope = ScopeUnknown
		t.Note = "placement not read: " + fs.Unsure
		return t
	}

	blockOnly = blockOnly || r.blockOnly
	if r.trailing {
		if i := startingAt(fs, r.line); i >= 0 && !fs.Decls[i].Skip {
			return anchor(fs, t, i, HowTrailing)
		}
		if i := innermost(fs, r.line); i >= 0 {
			return anchor(fs, t, i, HowInside)
		}
		if blockOnly {
			t.Scope, t.How = ScopeLine, HowTrailing
			t.Start, t.End = r.line, r.line
			t.DeclName = excerpt(lines[r.line-1])
			return t
		}
		t.Note = "trails a line that is not a declaration"
		return t
	}

	next := r.blockEnd + 1 // first line after the tag's run of comments
	// A comment that opens the file describes the file. It is placed only
	// when it sits directly above a named declaration; above a statement
	// (`set -e`, `defineOptions(...)`), an import or a package line it is
	// a header, and a tag in it is file-wide.
	header := lg.family != famBlock && !blockOnly0(r) && isHeader(fs, r, lines)
	if !r.docstring && next <= len(lines) && strings.TrimSpace(lines[next-1]) != "" {
		if i := startingAt(fs, next); i >= 0 {
			d := fs.Decls[i]
			if !d.Skip && (!header || (d.Named && d.Kind != "sfc-block" && d.Kind != "flag-macro")) {
				return anchor(fs, t, i, HowAbove)
			}
		} else if in := innermost(fs, r.line); in < 0 && blockOnly && !header {
			// No declarations here: the tag belongs to the block below it.
			end := blockEnd(lines, next)
			t.Scope, t.How = ScopeBlock, HowAbove
			t.Start, t.End = next, end
			t.DeclName, t.DeclKind = excerpt(lines[next-1]), "block"
			return t
		}
	}
	if i := innermost(fs, r.line); i >= 0 {
		return anchor(fs, t, i, HowInside)
	}

	first := 0
	for _, d := range fs.Decls {
		if !d.Skip && d.Kind != "sfc-block" {
			first = d.Start
			break
		}
	}
	switch {
	case header:
		t.Note = "is in the file's header comment, not above a declaration"
	case next > len(lines) || strings.TrimSpace(lines[next-1]) == "":
		t.Note = "a blank line separates the tag from the code below it"
	case first == 0 || r.line < first:
		t.Note = "sits above imports or the file header, not above a declaration"
	default:
		t.Note = "not directly above a declaration"
	}
	return t
}

func blockOnly0(r rawTag) bool { return r.blockOnly }

// isHeader reports whether the tag's comment opens the file (or, in a Vue
// component, its script): nothing but blank lines and a shebang come
// before it. Such a comment describes the file as a whole, so a tag in it
// is file-wide even when code follows without a blank line.
func isHeader(fs *FileScan, r rawTag, lines []string) bool {
	from := 0
	for _, d := range fs.Decls {
		if d.Kind == "sfc-block" && d.Start <= r.line && r.line <= d.End {
			if d.Name != "<script>" {
				return false
			}
			from = d.Start
		}
	}
	for i := from; i < r.blockStart-1 && i < len(lines); i++ {
		l := strings.TrimSpace(lines[i])
		if l == "" || (i == 0 && strings.HasPrefix(l, "#!")) || l == "<?php" {
			continue
		}
		return false
	}
	return true
}

// soleTest applies the one exception to "no file-wide tags": in an
// end-to-end test file that holds exactly one test, a tag left at the top
// is read as belonging to that test.
// @spec-link [[rule_atd_e2e_tests_link_any_type]]
func soleTest(fs *FileScan) {
	if !fs.IsE2E {
		return
	}
	only := -1
	for i, d := range fs.Decls {
		if d.Kind == "test" {
			if only >= 0 {
				return
			}
			only = i
		}
	}
	if only < 0 {
		return
	}
	for i, t := range fs.Tags {
		if t.Scope == ScopeFile && t.Line < fs.Decls[only].Start {
			t.Note = ""
			fs.Tags[i] = anchor(fs, t, only, HowSoleTest)
		}
	}
}

var closerRegex = regexp.MustCompile(`^(\}|\)|\]|fi\b|done\b|esac\b|else\b|elif\b|end\b|</|then\b|do\b)`)

// blockEnd returns the last line of the block that starts at line start
// (1-based): its backslash continuations, the lines indented deeper than
// it, and a closing line (}, fi, done, </tag>) at its own indent.
// @spec-link [[rule_atd_tags_in_declaration_less_files]]
func blockEnd(lines []string, start int) int {
	base := indentOf(lines[start-1])
	end := start
	cont := strings.HasSuffix(strings.TrimRight(lines[start-1], " \t\r"), "\\")
	for i := start + 1; i <= len(lines); i++ {
		l := lines[i-1]
		trim := strings.TrimSpace(l)
		if cont {
			end = i
			cont = strings.HasSuffix(strings.TrimRight(l, " \t\r"), "\\")
			continue
		}
		if trim == "" {
			// A blank line stays in the block only if deeper lines follow.
			j := i + 1
			for j <= len(lines) && strings.TrimSpace(lines[j-1]) == "" {
				j++
			}
			if j <= len(lines) && indentOf(lines[j-1]) > base {
				continue
			}
			break
		}
		ind := indentOf(l)
		if ind > base {
			end = i
			cont = strings.HasSuffix(strings.TrimRight(l, " \t\r"), "\\")
			continue
		}
		if ind == base && end > start && closerRegex.MatchString(trim) {
			end = i
			continue
		}
		break
	}
	return end
}

func indentOf(l string) int {
	n := 0
	for _, c := range l {
		switch c {
		case ' ':
			n++
		case '\t':
			n += 8
		default:
			return n
		}
	}
	return n
}

// excerpt shortens a line of code to serve as the name of an unnamed anchor.
func excerpt(l string) string {
	l = strings.Join(strings.Fields(l), " ")
	if len(l) > 60 {
		l = l[:57] + "..."
	}
	return l
}

var testSegments = map[string]bool{"test": true, "tests": true, "__tests__": true, "e2e": true, "spec": true, "specs_test": true}

var (
	camelTestExt  = map[string]bool{".php": true, ".java": true, ".kt": true, ".cs": true, ".cpp": true, ".cc": true, ".cxx": true, ".swift": true, ".scala": true}
	camelTestStem = regexp.MustCompile(`[a-z0-9](Test|Tests|TestCase|IT)$`)
)

// IsTestPath reports whether a path names a test file by the conventions
// of the languages in use.
func IsTestPath(rel string) bool {
	rel = filepath.ToSlash(rel)
	base := filepath.Base(rel)
	stem := strings.TrimSuffix(base, filepath.Ext(base))
	if strings.HasSuffix(stem, "_test") || strings.HasPrefix(stem, "test_") ||
		strings.Contains(base, ".test.") || strings.Contains(base, ".spec.") ||
		strings.Contains(base, ".e2e.") || base == "conftest.py" || strings.HasSuffix(base, ".bats") {
		return true
	}
	// FooTest.php, FooTests.cs, WidgetTest.cpp: the xUnit naming.
	if camelTestExt[strings.ToLower(filepath.Ext(base))] && camelTestStem.MatchString(stem) {
		return true
	}
	segs := strings.Split(rel, "/")
	for _, s := range segs[:len(segs)-1] {
		if testSegments[s] {
			return true
		}
	}
	return false
}

var e2eSegments = map[string]bool{"e2e": true, "end-to-end": true, "end_to_end": true, "endtoend": true, "playwright": true, "cypress": true}

var e2eImports = [][]byte{[]byte("@playwright/test"), []byte("from \"cypress\""), []byte("from 'cypress'"), []byte("cy.visit(")}

// @spec-link [[rule_atd_e2e_tests_link_any_type]]
func isE2E(rel string, content []byte, patterns []string) bool {
	segs := strings.Split(rel, "/")
	base := segs[len(segs)-1]
	if strings.Contains(base, ".e2e.") || strings.HasSuffix(base, ".cy.ts") || strings.HasSuffix(base, ".cy.js") {
		return true
	}
	for _, s := range segs[:len(segs)-1] {
		if e2eSegments[s] {
			return true
		}
	}
	for _, p := range patterns {
		p = strings.Trim(filepath.ToSlash(p), "/")
		if ok, _ := filepath.Match(p, rel); ok {
			return true
		}
		if strings.HasPrefix(rel, p+"/") {
			return true
		}
		for _, s := range segs {
			if ok, _ := filepath.Match(p, s); ok {
				return true
			}
		}
	}
	// An import of an end-to-end framework counts only in a test file: a
	// source file can mention the same text for other reasons.
	if IsTestPath(rel) {
		for _, m := range e2eImports {
			if bytes.Contains(content, m) {
				return true
			}
		}
	}
	return false
}
