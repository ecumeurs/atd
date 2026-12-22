package links

import (
	"regexp"
	"strings"
)

// Contexts a run of statements can be read in.
const (
	ctxTop = iota
	ctxMember
	ctxSuite
)

// braceDecls reads the declarations of a brace language from line index
// from (inclusive) to to (exclusive). The second result is non-empty when
// the braces did not balance, in which case nothing read is trustworthy.
func braceDecls(lx *lexed, lg *language, from, to int) ([]Decl, string) {
	decls, ok := braceRun(lx, lg, from, to, ctxTop, "")
	if !ok {
		return decls, "brackets do not balance (unusual syntax for a ." + lg.name + " file)"
	}
	return decls, ""
}

func braceRun(lx *lexed, lg *language, from, to, ctx int, prefix string) ([]Decl, bool) {
	var out []Decl
	depth, start, pending := 0, -1, -1
	balanced := true
	for i := from; i < to; i++ {
		code := lx.code[i]
		trim := strings.TrimSpace(code)
		if start == -1 {
			if trim == "" {
				continue
			}
			start = i
			if lg.c && strings.HasPrefix(trim, "#") {
				j := i
				for j < to-1 && strings.HasSuffix(strings.TrimRight(lx.code[j], " \t\r"), "\\") {
					j++
				}
				d := Decl{Kind: "preprocessor", Skip: true, Start: i + 1, End: j + 1}
				if m := cDefine.FindStringSubmatch(trim); m != nil {
					d = Decl{Name: "#define " + m[1], Kind: "macro", Named: true, Start: i + 1, End: j + 1}
					// A define with no value is a switch (an include
					// guard, _GNU_SOURCE): file headers sit right above
					// these, so a header comment is not placed on one.
					if strings.TrimSpace(trim[strings.Index(trim, m[1])+len(m[1]):]) == "" {
						d.Kind = "flag-macro"
					}
				}
				out = append(out, d)
				i, start = j, -1
				continue
			}
		}
		for k := 0; k < len(code); k++ {
			switch code[k] {
			case '{', '(', '[':
				depth++
			case '}', ')', ']':
				depth--
			}
		}
		if depth < 0 {
			balanced = false
			depth = 0
		}
		if depth != 0 || !terminated(lx, lg, i, to) {
			continue
		}
		text := strings.Join(strings.Fields(strings.Join(lx.code[start:i+1], " ")), " ")
		if isAnnotation(text) {
			if pending == -1 {
				pending = start
			}
			start = -1
			continue
		}
		d, bodyCtx, childPrefix := classify(lg, ctx, prefix, text, lx, start, i)
		d.Start, d.End = start+1, i+1
		if pending != -1 {
			d.Start = pending + 1
			pending = -1
		}
		out = append(out, d)
		if bodyCtx >= 0 {
			if open := firstBraceLine(lx, start, i); open >= 0 && open < i {
				kids, _ := braceRun(lx, lg, open+1, i, bodyCtx, childPrefix)
				out = append(out, kids...)
			}
		}
		start = -1
	}
	if start != -1 || depth != 0 {
		balanced = false
	}
	return out, balanced
}

var annotationRegex = regexp.MustCompile(`^(@[\w.$]+(\s*\(.*\))?|#!?\[.*\]|\[[\w.:, ()"=]+\]|template\s*<.*>)$`)

// isAnnotation reports whether a statement is only a decorator or
// attribute, which belongs to the declaration after it.
func isAnnotation(text string) bool { return annotationRegex.MatchString(text) }

func firstBraceLine(lx *lexed, from, to int) int {
	for i := from; i <= to; i++ {
		if strings.IndexByte(lx.code[i], '{') >= 0 {
			return i
		}
	}
	return -1
}

func lastChar(s string) byte {
	s = strings.TrimRight(s, " \t\r")
	if s == "" {
		return 0
	}
	return s[len(s)-1]
}

var continuesRegex = regexp.MustCompile(`^(\.|\?|:|\+|-|\*|/|&&|\|\||\||&|=|\{|\(|\[|,|\)|\]|\}|extends\b|implements\b|instanceof\b|in\b|as\b|satisfies\b|else\b|catch\b|finally\b|throws\b|where\b|->|<)`)

// terminated reports whether the statement being read ends on line i,
// given that its brackets balance there.
func terminated(lx *lexed, lg *language, i, to int) bool {
	last := lastChar(lx.code[i])
	nextIdx := i + 1
	for nextIdx < to && strings.TrimSpace(lx.code[nextIdx]) == "" {
		nextIdx++
	}
	next := ""
	if nextIdx < to {
		next = strings.TrimSpace(lx.code[nextIdx])
	}
	if lg.c {
		if last == ';' || last == '}' {
			return true
		}
		// A macro call on its own line, followed by a blank line.
		return last == ')' && nextIdx > i+1
	}
	if lg == langCSS {
		return last == ';' || last == '}'
	}
	switch last {
	case ';':
		return true
	case '}':
		return !startsWithAny(next, "else", "catch", "finally", ".", ")", ",", "as ", "satisfies ")
	case '=', ',', '+', '-', '*', '/', '%', '&', '|', '^', '?', ':', '(', '[', '{', '.', '<', '!', '~', '\\':
		return false
	case '>':
		if strings.HasSuffix(strings.TrimRight(lx.code[i], " \t\r"), "=>") {
			return false
		}
	}
	if next == "" {
		return true
	}
	return !continuesRegex.MatchString(next)
}

func startsWithAny(s string, ps ...string) bool {
	for _, p := range ps {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}

func classify(lg *language, ctx int, prefix, text string, lx *lexed, start, end int) (Decl, int, string) {
	var d Decl
	bodyCtx := -1
	childPrefix := ""
	switch {
	case lg.js:
		d, bodyCtx, childPrefix = classifyJS(ctx, prefix, text, lx, start, end)
	case lg.c:
		d, bodyCtx = classifyC(text)
	case lg == langCSS:
		d = classifyCSS(text)
	default:
		d, bodyCtx, childPrefix = classifyGeneric(ctx, prefix, text)
	}
	if !d.Named && !d.Skip {
		d.Kind = "statement"
		d.Name = excerpt(lx.lines[start])
	}
	d.Container = bodyCtx >= 0
	return d, bodyCtx, childPrefix
}

var (
	jsModifiers = regexp.MustCompile(`^(export|default|declare|async|abstract|public|private|protected|static|readonly|override|accessor)\s+`)
	jsImport    = regexp.MustCompile(`^(import\b|export\s*(\*|\{)|["']use |(const|let|var)\s+[^=]+=\s*(await\s+)?(require|import)\s*\()`)
	jsFunc      = regexp.MustCompile(`^function\s*\*?\s*([\w$]+)`)
	jsClass     = regexp.MustCompile(`^class\s+([\w$]+)`)
	jsType      = regexp.MustCompile(`^(interface|type|enum|namespace|module)\s+([\w$.]+)`)
	jsVar       = regexp.MustCompile(`^(const|let|var)\s+([\w$]+|\{[^}]*\}|\[[^\]]*\])`)
	jsTest      = regexp.MustCompile(`^(test|it|describe|suite|context|specify|bench|fdescribe|xdescribe|fit|xit)((?:\.[\w$]+)*)\s*\(`)
	jsAccessor  = regexp.MustCompile(`^(get|set)\s+([\w$#]+)\s*\(`)
	jsMethod    = regexp.MustCompile(`^\*?\s*([\w$#]+)\s*(<[^>(]*>)?\s*\(`)
	jsField     = regexp.MustCompile(`^([\w$#]+)\s*[?!]?\s*(:|=|;|$)`)
	jsHooks     = map[string]bool{"beforeEach": true, "afterEach": true, "beforeAll": true, "afterAll": true, "use": true, "setTimeout": true, "extend": true, "configure": true, "step": true, "info": true}
	jsKeywords  = map[string]bool{"if": true, "for": true, "while": true, "switch": true, "return": true, "catch": true, "try": true, "do": true, "else": true, "new": true, "throw": true, "await": true}
)

func classifyJS(ctx int, prefix, text string, lx *lexed, start, end int) (Decl, int, string) {
	if jsImport.MatchString(text) {
		return Decl{Kind: "import", Skip: true}, -1, ""
	}
	t := text
	isDefault := false
	for {
		m := jsModifiers.FindString(t)
		if m == "" {
			break
		}
		if strings.HasPrefix(m, "default") {
			isDefault = true
		}
		t = t[len(m):]
	}
	name := func(n string) string { return prefix + n }
	if m := jsTest.FindStringSubmatch(t); m != nil {
		mods := strings.Split(strings.TrimPrefix(m[2], "."), ".")
		suite := m[1] == "describe" || m[1] == "suite" || m[1] == "context" || m[1] == "fdescribe" || m[1] == "xdescribe"
		for _, mod := range mods {
			if jsHooks[mod] {
				return Decl{}, -1, ""
			}
			if mod == "describe" {
				suite = true
			}
		}
		title := firstString(strings.Join(lx.lines[start:end+1], "\n"))
		if title == "" {
			if suite { // an untitled group still holds tests
				return Decl{}, ctxSuite, prefix
			}
			return Decl{}, -1, ""
		}
		if suite {
			return Decl{Name: "suite: " + suitePath(prefix, title), Kind: "suite", Named: true}, ctxSuite, suitePath(prefix, title) + " › "
		}
		return Decl{Name: "test: " + suitePath(prefix, title), Kind: "test", Named: true}, -1, ""
	}
	if ctx == ctxSuite {
		prefix = "" // helpers declared inside a suite keep their plain name
	}
	if m := jsFunc.FindStringSubmatch(t); m != nil {
		return Decl{Name: name(m[1]), Kind: "func", Named: true}, -1, ""
	}
	if m := jsClass.FindStringSubmatch(t); m != nil {
		return Decl{Name: "class " + m[1], Kind: "class", Named: true}, ctxMember, m[1] + "."
	}
	if m := jsType.FindStringSubmatch(t); m != nil {
		if m[1] == "namespace" || m[1] == "module" {
			return Decl{Name: m[1] + " " + m[2], Kind: "namespace", Named: true}, ctxTop, m[2] + "."
		}
		return Decl{Name: m[1] + " " + m[2], Kind: "type", Named: true}, -1, ""
	}
	if m := jsVar.FindStringSubmatch(t); m != nil {
		return Decl{Name: name(strings.Join(strings.Fields(m[2]), " ")), Kind: m[1], Named: true}, -1, ""
	}
	if ctx == ctxMember {
		if m := jsAccessor.FindStringSubmatch(t); m != nil {
			return Decl{Name: name(m[2]), Kind: "method", Named: true}, -1, ""
		}
		if m := jsMethod.FindStringSubmatch(t); m != nil && !jsKeywords[m[1]] {
			return Decl{Name: name(m[1]), Kind: "method", Named: true}, -1, ""
		}
		if m := jsField.FindStringSubmatch(t); m != nil {
			return Decl{Name: name(m[1]), Kind: "field", Named: true}, -1, ""
		}
	}
	if isDefault {
		return Decl{Name: "default export", Kind: "const", Named: true}, -1, ""
	}
	return Decl{}, -1, ""
}

func suitePath(prefix, title string) string {
	if strings.Contains(prefix, " › ") {
		return prefix + title
	}
	return title
}

// firstString returns the content of the first string literal in s.
func firstString(s string) string {
	for i := 0; i < len(s); i++ {
		if c := s[i]; c == '"' || c == '\'' || c == '`' {
			for j := i + 1; j < len(s); j++ {
				if s[j] == '\\' {
					j++
				} else if s[j] == c {
					return s[i+1 : j]
				} else if s[j] == '\n' && c != '`' {
					break
				}
			}
			return ""
		}
	}
	return ""
}

var (
	cDefine    = regexp.MustCompile(`^#\s*define\s+(\w+)`)
	cAggregate = regexp.MustCompile(`^((static|extern|const|typedef)\s+)*(struct|enum|union|class)\b\s*(\w+)?[^({;]*\{`)
	cContainer = regexp.MustCompile(`^(namespace\b[^{;(]*|extern\s+"\s*"\s*)\{`)
	cCallName  = regexp.MustCompile(`([\w:~]+)\s*\(`)
	cFnPointer = regexp.MustCompile(`\(\s*\*\s*(\w+)\s*\)\s*\(`)
	cVarName   = regexp.MustCompile(`(\w+)\s*(\[[^\]]*\]\s*)*(=|;|$)`)
	cLastIdent = regexp.MustCompile(`(\w+)\s*(\[[^\]]*\]\s*)*;\s*$`)
	cFirstEnum = regexp.MustCompile(`\{\s*(\w+)`)
	cNotAName  = map[string]bool{"if": true, "for": true, "while": true, "switch": true, "return": true, "sizeof": true, "__attribute__": true, "defined": true, "_Static_assert": true, "static_assert": true, "_Alignas": true, "alignas": true, "__declspec": true}
)

func classifyC(text string) (Decl, int) {
	if cContainer.MatchString(text) {
		return Decl{Kind: "namespace", Skip: true}, ctxTop
	}
	brace := strings.IndexByte(text, '{')
	paren := strings.IndexByte(text, '(')
	if strings.HasPrefix(text, "typedef") {
		if m := cFnPointer.FindStringSubmatch(text); m != nil {
			return Decl{Name: "typedef " + m[1], Kind: "type", Named: true}, -1
		}
		if m := cLastIdent.FindStringSubmatch(text); m != nil {
			return Decl{Name: "typedef " + m[1], Kind: "type", Named: true}, -1
		}
		return Decl{}, -1
	}
	if m := cAggregate.FindStringSubmatch(text); m != nil {
		switch {
		case m[4] != "":
			return Decl{Name: m[3] + " " + m[4], Kind: "type", Named: true}, -1
		case m[3] == "enum":
			if f := cFirstEnum.FindStringSubmatch(text); f != nil {
				return Decl{Name: "enum (" + f[1] + ", ...)", Kind: "type", Named: true}, -1
			}
		}
		if v := cLastIdent.FindStringSubmatch(text); v != nil {
			return Decl{Name: v[1], Kind: "var", Named: true}, -1
		}
		return Decl{}, -1
	}
	eq := strings.IndexByte(text, '=')
	if paren >= 0 && (eq < 0 || paren < eq) && (brace < 0 || paren < brace) {
		if m := cFnPointer.FindStringSubmatch(text); m != nil && brace < 0 {
			return Decl{Name: m[1], Kind: "var", Named: true}, -1
		}
		for _, m := range cCallName.FindAllStringSubmatch(text, -1) {
			if cNotAName[m[1]] {
				continue
			}
			kind := "func"
			if brace < 0 {
				kind = "prototype"
			}
			return Decl{Name: m[1], Kind: kind, Named: true}, -1
		}
		return Decl{}, -1
	}
	head := text
	if eq >= 0 {
		head = text[:eq+1]
	}
	if m := cVarName.FindStringSubmatch(head); m != nil && !cNotAName[m[1]] {
		return Decl{Name: m[1], Kind: "var", Named: true}, -1
	}
	return Decl{}, -1
}

func classifyCSS(text string) Decl {
	if strings.HasPrefix(text, "@import") || strings.HasPrefix(text, "@charset") || strings.HasPrefix(text, "@use") {
		return Decl{Kind: "import", Skip: true}
	}
	if i := strings.IndexByte(text, '{'); i > 0 {
		return Decl{Name: excerpt(text[:i]), Kind: "rule", Named: true}
	}
	return Decl{}
}

var (
	genImport    = regexp.MustCompile(`^(import\b|package\b|using\b|use\b|extern\s+crate\b|#include|mod\s+\w+\s*;|namespace\s+[\w.\\]+\s*;|require(_once)?\b|include(_once)?\b|<\?php|syntax\b|option\b)`)
	genModifiers = regexp.MustCompile(`^(pub(\([^)]*\))?|public|private|protected|internal|static|final|abstract|open|override|sealed|data|inline|suspend|async|unsafe|extern|export|virtual|partial|readonly|default|fileprivate|mutating|native|synchronized|lateinit|companion|case)\s+`)
	genContainer = regexp.MustCompile(`^(class|interface|struct|enum|trait|object|record|protocol|extension|impl|mod|namespace|union|actor|message|service)\b\s*([^{(:]*)`)
	genFunc      = regexp.MustCompile(`^(fn|func|fun|def|function|rpc)\s+(?:\([^)]*\)\s*)?([\w$]+)`)
	genVar       = regexp.MustCompile(`^(val|var|let|const|static|type|typealias)\s+(?:mut\s+)?([\w$]+)`)
	genField     = regexp.MustCompile(`([\w$]+)\s*(=[^=>]|;|$)`)
)

func classifyGeneric(ctx int, prefix, text string) (Decl, int, string) {
	if genImport.MatchString(text) {
		return Decl{Kind: "import", Skip: true}, -1, ""
	}
	t := text
	for {
		m := genModifiers.FindString(t)
		if m == "" {
			break
		}
		t = t[len(m):]
	}
	hasBody := strings.IndexByte(t, '{') >= 0
	if m := genContainer.FindStringSubmatch(t); m != nil {
		n := strings.TrimSpace(m[2])
		if i := strings.IndexAny(n, "<"); i > 0 && m[1] != "impl" {
			n = n[:i]
		}
		n = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(n), "where"))
		if n == "" {
			return Decl{}, -1, ""
		}
		d := Decl{Name: m[1] + " " + n, Kind: "class", Named: true}
		if hasBody {
			short := n
			if f := strings.Fields(n); len(f) > 0 {
				short = f[len(f)-1]
			}
			return d, ctxMember, short + "."
		}
		return d, -1, ""
	}
	if m := genFunc.FindStringSubmatch(t); m != nil {
		return Decl{Name: prefix + m[2], Kind: "func", Named: true}, -1, ""
	}
	if m := genVar.FindStringSubmatch(t); m != nil {
		return Decl{Name: prefix + m[2], Kind: "var", Named: true}, -1, ""
	}
	brace := strings.IndexByte(t, '{')
	paren := strings.IndexByte(t, '(')
	eq := strings.IndexByte(t, '=')
	if paren > 0 && (eq < 0 || paren < eq) && (brace < 0 || paren < brace) {
		for _, m := range cCallName.FindAllStringSubmatch(t, 1) {
			if !jsKeywords[m[1]] && ctx == ctxMember {
				return Decl{Name: prefix + m[1], Kind: "method", Named: true}, -1, ""
			}
		}
		return Decl{}, -1, ""
	}
	if ctx == ctxMember {
		if m := genField.FindStringSubmatch(t); m != nil {
			return Decl{Name: prefix + m[1], Kind: "field", Named: true}, -1, ""
		}
	}
	return Decl{}, -1, ""
}
