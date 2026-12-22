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
	// ctxObject: the members of an object literal, separated by commas.
	ctxObject
)

// braceDecls reads the declarations of a brace language from line index
// from (inclusive) to to (exclusive). The second result is non-empty when
// the braces did not balance, in which case nothing read is trustworthy.
func braceDecls(lx *lexed, lg *language, from, to int) ([]Decl, string) {
	if lg.c {
		hideSplitBranches(lx)
	}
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
	sigOnly := false // the last declaration was a body-less signature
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
					// A define with no value (an include guard) or with a
					// reserved name (_GNU_SOURCE, _POSIX_C_SOURCE 200809L)
					// is a switch: file headers sit right above these, so
					// a header comment is not placed on one.
					if strings.HasPrefix(m[1], "_") || strings.TrimSpace(trim[strings.Index(trim, m[1])+len(m[1]):]) == "" {
						d.Kind = "flag-macro"
					}
				}
				out = append(out, d)
				i, start = j, -1
				continue
			}
			if lg.c && cppLabelOnly(trim) {
				// "public:" on its own line separates members.
				out = append(out, Decl{Kind: "label", Skip: true, Start: i + 1, End: i + 1})
				start, pending = -1, -1
				continue
			}
			if lg.c && cppMacroOnly(trim) {
				next := ""
				for j := i + 1; j < to; j++ {
					if next = strings.TrimSpace(lx.code[j]); next != "" {
						break
					}
				}
				if !strings.HasPrefix(next, "{") {
					if strings.Contains(trim, "(") {
						// MACRO(args) alone: a statement of its own.
						out = append(out, Decl{Name: excerpt(lx.lines[i]), Kind: "statement", Start: i + 1, End: i + 1})
						pending = -1
					} else if pending == -1 {
						// EXPORT_API alone: belongs to what follows.
						pending = i
					}
					start = -1
					continue
				}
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
		if depth != 0 || !terminated(lx, lg, ctx, i, to) {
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
		// Overloads: signatures without a body directly followed by a
		// declaration of the same name are one declaration.
		if n := len(out); n > 0 && sigOnly && d.Named && out[n-1].Name == d.Name && out[n-1].Kind == d.Kind && (d.Kind == "func" || d.Kind == "method") {
			d.Start = out[n-1].Start
			out = out[:n-1]
		}
		sigOnly = lg.js && d.Named && (d.Kind == "func" || d.Kind == "method") && strings.HasSuffix(text, ";") && !strings.HasSuffix(text, "};")
		var kids []Decl
		if bodyCtx >= 0 {
			if open := firstBraceLine(lx, start, i); open >= 0 && open < i {
				kids, _ = braceRun(lx, lg, open+1, i, bodyCtx, childPrefix)
			}
		}
		// An object nested in an object literal is listed only when it
		// holds functions.
		if d.Kind != "object" || len(kids) > 0 {
			out = append(out, d)
			out = append(out, kids...)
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
func terminated(lx *lexed, lg *language, ctx, i, to int) bool {
	last := lastChar(lx.code[i])
	nextIdx := i + 1
	for nextIdx < to && strings.TrimSpace(lx.code[nextIdx]) == "" {
		nextIdx++
	}
	next := ""
	if nextIdx < to {
		next = strings.TrimSpace(lx.code[nextIdx])
	}
	if ctx == ctxObject {
		return last == ',' || next == ""
	}
	if lg.c {
		if last == ';' {
			return true
		}
		if last == '}' {
			// A constructor's initialiser list may end a line with '}'
			// ("b_{a, 2}") before the body opens on the next.
			return !strings.HasPrefix(next, "{") && !strings.HasPrefix(next, ",")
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
		d, bodyCtx, childPrefix = classifyCPP(ctx, prefix, text, lx, start, end)
	case lg.php:
		d, bodyCtx, childPrefix = classifyPHP(ctx, prefix, text, lx, start, end)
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
	jsObjInit   = regexp.MustCompile(`^(const|let|var)\s+([\w$]+)\s*(?::[^=]+)?=\s*(?:[\w$.]+\s*\(\s*)?\{`)
	jsObjExpr   = regexp.MustCompile(`^(?:[\w$.]+\s*\(\s*)?\{`)
	jsExports   = regexp.MustCompile(`^(?:module\.)?exports(?:\.([\w$]+))?\s*=\s*(.*)$`)
	jsProto     = regexp.MustCompile(`^([\w$]+)\.prototype\.([\w$]+)\s*=`)
	jsObjKey    = regexp.MustCompile(`^([\w$]+)\s*:\s*(.*)$`)
	jsHooks     = map[string]bool{"beforeEach": true, "afterEach": true, "beforeAll": true, "afterAll": true, "use": true, "setTimeout": true, "extend": true, "configure": true, "step": true, "info": true}
	jsKeywords  = map[string]bool{"if": true, "for": true, "while": true, "switch": true, "return": true, "catch": true, "try": true, "do": true, "else": true, "new": true, "throw": true, "await": true}
)

// jsIsFunction reports whether the value of a property is a function:
// "function ...", "async ...", "(a, b) => ...", "x => ...".
func jsIsFunction(v string) bool {
	v = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(v), "async "))
	if strings.HasPrefix(v, "function") {
		return true
	}
	rest := v
	if strings.HasPrefix(v, "(") {
		j := matchClose(v, 0)
		if j < 0 {
			return false
		}
		rest = v[j+1:]
	} else {
		k := 0
		for k < len(v) && isIdent(v[k]) {
			k++
		}
		if k == 0 {
			return false
		}
		rest = v[k:]
	}
	arrow := strings.Index(rest, "=>")
	return arrow >= 0 && !strings.ContainsAny(rest[:arrow], "{(,")
}

// classifyJSMember names one member of an object literal. Only functions
// and the objects that hold functions are declarations; data is not.
func classifyJSMember(prefix, text string) (Decl, int, string) {
	t := strings.TrimSpace(strings.TrimSuffix(text, ","))
	for _, m := range []string{"async ", "static ", "*"} {
		t = strings.TrimSpace(strings.TrimPrefix(t, m))
	}
	if m := jsAccessor.FindStringSubmatch(t); m != nil {
		return Decl{Name: prefix + m[2], Kind: "method", Named: true}, -1, ""
	}
	if m := jsObjKey.FindStringSubmatch(t); m != nil {
		switch {
		case jsIsFunction(m[2]):
			return Decl{Name: prefix + m[1], Kind: "method", Named: true}, -1, ""
		case strings.HasPrefix(m[2], "{"):
			return Decl{Name: prefix + m[1], Kind: "object", Named: true}, ctxObject, prefix + m[1] + "."
		}
		return Decl{Kind: "property", Skip: true}, -1, ""
	}
	if m := jsMethod.FindStringSubmatch(t); m != nil && !jsKeywords[m[1]] && strings.Contains(t, "{") {
		return Decl{Name: prefix + m[1], Kind: "method", Named: true}, -1, ""
	}
	return Decl{Kind: "property", Skip: true}, -1, ""
}

func classifyJS(ctx int, prefix, text string, lx *lexed, start, end int) (Decl, int, string) {
	if ctx == ctxObject {
		return classifyJSMember(prefix, text)
	}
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
		if m[1] == "interface" && strings.Contains(t, "{") {
			return Decl{Name: m[1] + " " + m[2], Kind: "type", Named: true}, ctxMember, m[2] + "."
		}
		return Decl{Name: m[1] + " " + m[2], Kind: "type", Named: true}, -1, ""
	}
	if m := jsObjInit.FindStringSubmatch(t); m != nil {
		// An object literal: its function members are declarations.
		return Decl{Name: name(m[2]), Kind: m[1], Named: true}, ctxObject, name(m[2]) + "."
	}
	if m := jsVar.FindStringSubmatch(t); m != nil {
		return Decl{Name: name(strings.Join(strings.Fields(m[2]), " ")), Kind: m[1], Named: true}, -1, ""
	}
	if ctx == ctxTop {
		if m := jsExports.FindStringSubmatch(t); m != nil {
			switch {
			case m[1] != "":
				return Decl{Name: m[1], Kind: "const", Named: true}, -1, ""
			case jsObjExpr.MatchString(m[2]):
				return Decl{Name: "module.exports", Kind: "const", Named: true}, ctxObject, ""
			}
			return Decl{Name: "module.exports", Kind: "const", Named: true}, -1, ""
		}
		if m := jsProto.FindStringSubmatch(t); m != nil {
			return Decl{Name: m[1] + "." + m[2], Kind: "method", Named: true}, -1, ""
		}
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
		if jsObjExpr.MatchString(t) {
			// export default { ... } / defineComponent({ ... })
			return Decl{Name: "default export", Kind: "const", Named: true}, ctxObject, ""
		}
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
	cCallName  = regexp.MustCompile(`([\w:~]+)\s*\(`)
	cFnPointer = regexp.MustCompile(`\(\s*\*\s*(\w+)\s*\)\s*\(`)
	cLastIdent = regexp.MustCompile(`(\w+)\s*(\[[^\]]*\]\s*)*;\s*$`)
	cFirstEnum = regexp.MustCompile(`\{\s*(\w+)`)
)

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
