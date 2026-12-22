package links

import (
	"regexp"
	"strings"
)

// This file reads the declarations of C and C++ sources. It is not a
// compiler front end: it reads one statement at a time (the statement
// reader hands it text with comments removed and strings blanked) and
// names what the statement declares. It knows the shapes that make C++
// hard to read by regular expression alone: templates, qualified names,
// operators, constructors with initialiser lists, access labels, test
// macros, and conditional compilation that splits a brace pair.

var (
	cppLabel      = regexp.MustCompile(`^((public|private|protected)(\s+(slots|Q_SLOTS))?|signals|Q_SIGNALS|slots|Q_SLOTS)\s*:`)
	cppSpecifier  = regexp.MustCompile(`^(static|inline|extern|constexpr|consteval|constinit|virtual|explicit|friend|mutable|thread_local|typename|export|register|__inline__|__inline|__forceinline|_Noreturn|__extension__)\b\s*`)
	cppAttrCall   = regexp.MustCompile(`^(__attribute__|alignas|__declspec|_Alignas)\s*\(`)
	cppAggregate  = regexp.MustCompile(`^(class|struct|union|enum)\b\s*`)
	cppNamespace  = regexp.MustCompile(`^namespace\b[^{;=(]*(\{|=|;|$)`)
	cppUsingAlias = regexp.MustCompile(`^using\s+(\w+)\s*(\[\[[^\]]*\]\]\s*)?=`)
	cppNameBefore = regexp.MustCompile(`([~\w:]+)\s*$`)
	cppVarName    = regexp.MustCompile(`([\w:]+)\s*(\[[^\]]*\]\s*)*(:\s*\w+\s*)?$`)
	cppAllCaps    = regexp.MustCompile(`^[A-Z_][A-Z0-9_]*$`)
	cppMacroLine  = regexp.MustCompile(`^[A-Z_][A-Z0-9_]*(\s*\(.*\))?$`)
	cppTestMacro  = regexp.MustCompile(`^(TEST|TEST_F|TEST_P|TYPED_TEST|TYPED_TEST_P|TEST_CASE|TEST_CASE_METHOD|TEMPLATE_TEST_CASE|SCENARIO|BOOST_AUTO_TEST_CASE|BOOST_FIXTURE_TEST_CASE|BOOST_DATA_TEST_CASE)$`)
	cppDefaulted  = regexp.MustCompile(`=\s*default\b`)
	cppNotAName   = map[string]bool{"if": true, "for": true, "while": true, "switch": true, "return": true, "sizeof": true, "__attribute__": true, "defined": true, "_Static_assert": true, "static_assert": true, "_Alignas": true, "alignas": true, "__declspec": true, "decltype": true, "noexcept": true, "requires": true, "throw": true, "typeof": true, "__typeof__": true, "alignof": true, "catch": true}
)

// cppLabelOnly reports whether a line is just an access label.
func cppLabelOnly(trim string) bool {
	m := cppLabel.FindString(trim)
	return m != "" && strings.TrimSpace(trim[len(m):]) == ""
}

// cppMacroOnly reports whether a line is a macro invocation standing alone
// (Q_OBJECT, EXPORT_API, DECLARE_THING(x)) with balanced parentheses.
func cppMacroOnly(trim string) bool {
	if !cppMacroLine.MatchString(trim) {
		return false
	}
	return strings.Count(trim, "(") == strings.Count(trim, ")")
}

// matchClose returns the index of the bracket that closes the one at i.
func matchClose(s string, i int) int {
	open := s[i]
	var shut byte
	switch open {
	case '(':
		shut = ')'
	case '[':
		shut = ']'
	case '{':
		shut = '}'
	default:
		return -1
	}
	depth := 0
	for k := i; k < len(s); k++ {
		switch s[k] {
		case open:
			depth++
		case shut:
			depth--
			if depth == 0 {
				return k
			}
		}
	}
	return -1
}

// matchAngle returns the index of the '>' that closes the '<' at s[0], or
// -1 when the '<' is a comparison and not a template bracket.
func matchAngle(s string) int {
	angle, paren := 0, 0
	for k := 0; k < len(s); k++ {
		switch s[k] {
		case '<':
			angle++
		case '>':
			if k > 0 && s[k-1] == '-' {
				continue
			}
			angle--
			if angle == 0 {
				return k
			}
		case '(', '[':
			paren++
		case ')', ']':
			paren--
			if paren < 0 {
				return -1
			}
		case ';', '{', '}':
			return -1
		case '&', '|':
			if k+1 < len(s) && s[k+1] == s[k] {
				return -1 // "&&" or "||": an expression, not template arguments
			}
		}
	}
	return -1
}

// stripAngles removes template argument lists ("Grid<T, N>::resize" ->
// "Grid::resize", "std::function<void(int)> cb" -> "std::function cb").
func stripAngles(s string) string {
	if strings.IndexByte(s, '<') < 0 {
		return s
	}
	var out strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '<' && i > 0 && (isIdent(s[i-1]) || s[i-1] == ':') {
			if j := matchAngle(s[i:]); j > 0 {
				i += j
				continue
			}
		}
		out.WriteByte(s[i])
	}
	return out.String()
}

// operatorIndex returns where the keyword "operator" stands in s, or -1.
func operatorIndex(s string) int {
	from := 0
	for {
		k := strings.Index(s[from:], "operator")
		if k < 0 {
			return -1
		}
		k += from
		end := k + len("operator")
		if (k == 0 || !isIdent(s[k-1])) && (end == len(s) || !isIdent(s[end])) {
			return k
		}
		from = end
	}
}

// assignIndex returns the index of the first '=' in s that assigns (not
// part of ==, <=, >=, != or a compound operator), or -1.
func assignIndex(s string) int {
	for k := 0; k < len(s); k++ {
		if s[k] != '=' {
			continue
		}
		if k+1 < len(s) && s[k+1] == '=' {
			k++
			continue
		}
		if k > 0 && strings.IndexByte("=!<>+-*/%&|^", s[k-1]) >= 0 {
			continue
		}
		return k
	}
	return -1
}

func classifyCPP(ctx int, prefix, text string, lx *lexed, start, end int) (Decl, int, string) {
	t := text
strip:
	for {
		switch {
		case cppLabel.MatchString(t):
			m := cppLabel.FindString(t)
			if strings.HasPrefix(t[len(m):], ":") {
				break strip
			}
			t = strings.TrimSpace(t[len(m):])
		case strings.HasPrefix(t, "template") && (len(t) == 8 || !isIdent(t[8])):
			rest := strings.TrimSpace(t[8:])
			if strings.HasPrefix(rest, "<") {
				if j := matchAngle(rest); j > 0 {
					rest = strings.TrimSpace(rest[j+1:])
				}
			}
			t = rest
		case strings.HasPrefix(t, "[["):
			k := strings.Index(t, "]]")
			if k < 0 {
				break strip
			}
			t = strings.TrimSpace(t[k+2:])
		case cppAttrCall.MatchString(t):
			j := matchClose(t, strings.IndexByte(t, '('))
			if j < 0 {
				break strip
			}
			t = strings.TrimSpace(t[j+1:])
		case cppSpecifier.MatchString(t):
			t = t[len(cppSpecifier.FindString(t)):]
			if strings.HasPrefix(t, `"`) { // extern "C"
				if k := strings.IndexByte(t[1:], '"'); k >= 0 {
					t = strings.TrimSpace(t[k+2:])
				}
			}
		default:
			break strip
		}
	}
	switch {
	case t == "" || t == ";":
		return Decl{Kind: "empty", Skip: true}, -1, ""
	case strings.HasPrefix(t, "{"): // extern "C" { ... }
		return Decl{Kind: "namespace", Skip: true}, ctxTop, prefix
	case cppNamespace.MatchString(t):
		if m := cppNamespace.FindStringSubmatch(t); m[1] == "{" {
			return Decl{Kind: "namespace", Skip: true}, ctxTop, prefix
		}
		return Decl{Kind: "namespace", Skip: true}, -1, ""
	case strings.HasPrefix(t, "using") && (len(t) == 5 || !isIdent(t[5])):
		if m := cppUsingAlias.FindStringSubmatch(t); m != nil {
			return Decl{Name: "using " + prefix + m[1], Kind: "type", Named: true}, -1, ""
		}
		return Decl{Kind: "import", Skip: true}, -1, ""
	case strings.HasPrefix(t, "typedef") && (len(t) == 7 || !isIdent(t[7])):
		if m := cFnPointer.FindStringSubmatch(t); m != nil {
			return Decl{Name: "typedef " + m[1], Kind: "type", Named: true}, -1, ""
		}
		if m := cLastIdent.FindStringSubmatch(t); m != nil {
			return Decl{Name: "typedef " + m[1], Kind: "type", Named: true}, -1, ""
		}
		return Decl{}, -1, ""
	}
	if cppAggregate.MatchString(t) {
		if d, bodyCtx, childPrefix, ok := cppAggregateDecl(ctx, prefix, t); ok {
			return d, bodyCtx, childPrefix
		}
	}
	return cppDeclarator(ctx, prefix, t, lx, start, end)
}

// cppAggregateDecl reads "class X ... {", "struct X {", "enum class X {"
// and forward declarations. ok is false when the statement only uses the
// keyword in a type ("struct foo *make(void)", "struct foo bar;").
func cppAggregateDecl(ctx int, prefix, t string) (Decl, int, string, bool) {
	kw := strings.TrimSpace(cppAggregate.FindString(t))
	brace := strings.IndexByte(t, '{')
	head := t
	if brace >= 0 {
		head = t[:brace]
	}
	if strings.ContainsAny(head, "(=") {
		return Decl{}, -1, "", false
	}
	rest := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(head[len(kw):]), ";"))
	if kw == "enum" {
		rest = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(rest, "class "), "struct "))
	}
	// Drop the base clause or underlying type: a single ':' (not "::").
	for k := 0; k < len(rest); k++ {
		if rest[k] == ':' {
			if k+1 < len(rest) && rest[k+1] == ':' {
				k++
				continue
			}
			rest = rest[:k]
			break
		}
	}
	var words []string
	for _, w := range strings.Fields(stripAngles(rest)) {
		if w != "final" && !strings.ContainsAny(w, "[]") {
			words = append(words, w)
		}
	}
	if brace < 0 {
		if len(words) <= 1 { // "class Foo;": a forward declaration
			return Decl{Kind: "forward", Skip: true}, -1, "", true
		}
		return Decl{}, -1, "", false // "struct foo bar;": a variable
	}
	if len(words) == 0 {
		if kw == "enum" {
			if f := cFirstEnum.FindStringSubmatch(t); f != nil {
				return Decl{Name: "enum (" + f[1] + ", ...)", Kind: "type", Named: true}, -1, "", true
			}
		}
		if v := cLastIdent.FindStringSubmatch(t); v != nil {
			return Decl{Name: prefix + v[1], Kind: "var", Named: true}, -1, "", true
		}
		return Decl{}, -1, "", true
	}
	name := words[len(words)-1]
	d := Decl{Name: kw + " " + prefix + name, Kind: "type", Named: true}
	if kw == "enum" {
		return d, -1, "", true
	}
	return d, ctxMember, prefix + name + "::", true
}

// cppDeclarator names a function, a prototype, a variable or a field.
func cppDeclarator(ctx int, prefix, t string, lx *lexed, start, end int) (Decl, int, string) {
	qualify := func(name string) string {
		name = strings.TrimPrefix(name, "::")
		if ctx == ctxMember {
			return prefix + name
		}
		return name
	}
	fn := func(name, tail string) Decl {
		kind := "func"
		if !strings.Contains(tail, "{") && !cppDefaulted.MatchString(tail) {
			kind = "prototype"
		}
		return Decl{Name: qualify(name), Kind: kind, Named: true}
	}
	variable := func(head string) Decl {
		head = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(head), ";"))
		m := cppVarName.FindStringSubmatch(head)
		if m == nil || cppNotAName[m[1]] || len(strings.Fields(head)) < 2 {
			return Decl{}
		}
		kind := "var"
		if ctx == ctxMember {
			kind = "field"
		}
		return Decl{Name: qualify(m[1]), Kind: kind, Named: true}
	}

	if k := operatorIndex(t); k >= 0 && assignIndex(stripAngles(t[:k])) < 0 {
		qual := ""
		if m := regexp.MustCompile(`((?:\w+::)+)$`).FindString(stripAngles(t[:k])); m != "" {
			qual = m
		}
		rest := strings.TrimSpace(t[k+len("operator"):])
		sym := ""
		if strings.HasPrefix(rest, "()") {
			sym, rest = "()", rest[2:]
		} else if p := strings.IndexByte(rest, '('); p >= 0 {
			sym, rest = strings.TrimSpace(rest[:p]), rest[p:]
		} else {
			return Decl{}, -1, ""
		}
		if sym != "" && isIdent(sym[0]) {
			sym = " " + sym
		}
		tail := rest
		if j := matchClose(rest, 0); j >= 0 {
			tail = rest[j+1:]
		}
		return fn(qual+"operator"+sym, tail), -1, ""
	}

	s := stripAngles(t)
	pos := 0
	for pos < len(s) {
		p := strings.IndexByte(s[pos:], '(')
		if p < 0 {
			break
		}
		p += pos
		if eq := assignIndex(s[:p]); eq >= 0 {
			return variable(s[:eq]), -1, ""
		}
		if br := strings.IndexByte(s[:p], '{'); br >= 0 {
			return variable(s[:br]), -1, ""
		}
		m := cppNameBefore.FindStringSubmatch(s[:p])
		if m == nil {
			// "(" with no name before it: "int (*handler)(int)" declares
			// a function pointer when it has no body.
			if fp := cFnPointer.FindStringSubmatch(s[p:]); fp != nil && !strings.Contains(s, "{") {
				return Decl{Name: qualify(fp[1]), Kind: "var", Named: true}, -1, ""
			}
			return Decl{}, -1, ""
		}
		name := m[1]
		shut := matchClose(s, p)
		if shut < 0 {
			return Decl{}, -1, ""
		}
		if cppNotAName[name] {
			pos = shut + 1
			continue
		}
		tail := s[shut+1:]
		bare := strings.TrimSpace(s[:p]) == name // nothing before the name
		if cppTestMacro.MatchString(name) && strings.Contains(tail, "{") {
			return Decl{Name: "test: " + cppTestTitle(lx, start, end, name), Kind: "test", Named: true}, -1, ""
		}
		if bare && cppAllCaps.MatchString(name) {
			return Decl{}, -1, "" // a macro invocation, not a declaration
		}
		return fn(name, tail), -1, ""
	}
	if eq := assignIndex(s); eq >= 0 {
		return variable(s[:eq]), -1, ""
	}
	if br := strings.IndexByte(s, '{'); br >= 0 {
		return variable(s[:br]), -1, ""
	}
	return variable(s), -1, ""
}

// cppTestTitle names a test from the arguments of its macro: the string
// when the first argument is one (Catch2, doctest), otherwise the
// identifiers joined by dots (GoogleTest's suite and test name).
func cppTestTitle(lx *lexed, start, end int, macro string) string {
	orig := strings.Join(lx.lines[start:end+1], "\n")
	k := strings.Index(orig, macro)
	if k < 0 {
		return macro
	}
	rest := orig[k+len(macro):]
	p := strings.IndexByte(rest, '(')
	if p < 0 {
		return macro
	}
	args := strings.TrimSpace(rest[p+1:])
	if strings.HasPrefix(args, `"`) {
		return firstString(args)
	}
	if j := strings.IndexByte(args, ')'); j >= 0 {
		args = args[:j]
	}
	var parts []string
	for _, a := range strings.Split(args, ",") {
		if a = strings.TrimSpace(a); a != "" {
			parts = append(parts, a)
		}
	}
	return strings.Join(parts, ".")
}

// ppGroup is one #if ... #endif group; each branch is a run of lines.
type ppGroup struct {
	branches  []*ppBranch
	firstZero bool // the group opens with "#if 0"
}

type ppBranch struct {
	from, to int // line indexes, the directive lines excluded
	kids     []*ppGroup
}

var ppDirective = regexp.MustCompile(`^#\s*(if|ifdef|ifndef|elif|elifdef|elifndef|else|endif)\b\s*(.*)$`)

// hideSplitBranches deals with conditional compilation that splits a pair
// of brackets:
//
//	#ifdef A
//	    if (x) {
//	#else
//	    if (y) {
//	#endif
//	    }
//
// Read as plain text this opens two braces and closes one. Where the
// branches of a group do not each balance on their own, only one branch
// is kept (the first, or the second after "#if 0") and the others are
// blanked. Groups whose branches balance are left alone, so both
// alternative definitions of a function are read.
func hideSplitBranches(lx *lexed) {
	groups, _ := parsePP(lx.code, 0, true)
	for _, g := range groups {
		resolvePP(lx, g)
	}
}

func parsePP(code []string, i int, top bool) ([]*ppGroup, int) {
	var out []*ppGroup
	for i < len(code) {
		m := ppDirective.FindStringSubmatch(strings.TrimSpace(code[i]))
		if m == nil {
			i++
			continue
		}
		switch m[1] {
		case "if", "ifdef", "ifndef":
			g := &ppGroup{firstZero: m[1] == "if" && strings.TrimSpace(m[2]) == "0"}
			b := &ppBranch{from: i + 1}
			g.branches = append(g.branches, b)
			i++
			for i < len(code) {
				var kids []*ppGroup
				kids, i = parsePP(code, i, false)
				b.kids = append(b.kids, kids...)
				b.to = i
				if i >= len(code) {
					break
				}
				d := ppDirective.FindStringSubmatch(strings.TrimSpace(code[i]))
				i++
				if d[1] == "endif" {
					break
				}
				b = &ppBranch{from: i}
				g.branches = append(g.branches, b)
			}
			out = append(out, g)
		default: // elif, else, endif: they close the run being read
			if top {
				i++
				continue
			}
			return out, i
		}
	}
	return out, i
}

// resolvePP returns the bracket balance a group contributes, hiding the
// branches that are not kept when the branches do not balance alone.
func resolvePP(lx *lexed, g *ppGroup) [3]int {
	deltas := make([][3]int, len(g.branches))
	uneven := false
	for bi, b := range g.branches {
		inKid := map[int]bool{}
		for _, k := range b.kids {
			d := resolvePP(lx, k)
			for x := range d {
				deltas[bi][x] += d[x]
			}
			lo, hi := k.branches[0].from-1, k.branches[len(k.branches)-1].to
			for l := lo; l <= hi; l++ {
				inKid[l] = true
			}
		}
		for l := b.from; l < b.to && l < len(lx.code); l++ {
			if inKid[l] {
				continue
			}
			for _, c := range []byte(lx.code[l]) {
				switch c {
				case '{':
					deltas[bi][0]++
				case '}':
					deltas[bi][0]--
				case '(':
					deltas[bi][1]++
				case ')':
					deltas[bi][1]--
				case '[':
					deltas[bi][2]++
				case ']':
					deltas[bi][2]--
				}
			}
		}
		if deltas[bi] != [3]int{} {
			uneven = true
		}
	}
	if !uneven {
		return [3]int{}
	}
	keep := 0
	if g.firstZero {
		keep = 1 // "#if 0" is dead code: keep the #else, if there is one
	}
	for bi, b := range g.branches {
		if bi == keep {
			continue
		}
		for l := b.from; l < b.to && l < len(lx.code); l++ {
			lx.code[l] = ""
		}
	}
	if keep >= len(deltas) {
		return [3]int{}
	}
	return deltas[keep]
}
