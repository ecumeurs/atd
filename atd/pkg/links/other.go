package links

import (
	"regexp"
	"strings"
)

var (
	pyDef    = regexp.MustCompile(`^(\s*)(async\s+)?(def|class)\s+(\w+)`)
	pyAssign = regexp.MustCompile(`^([A-Za-z_]\w*)\s*(:[^=]+)?=[^=]`)
	pyImport = regexp.MustCompile(`^(import|from)\b`)
)

// pythonDecls reads def/class (nested ones included) by indentation, and
// the statements at module level.
func pythonDecls(lx *lexed) []Decl {
	n := len(lx.code)
	// depthAt[i] is the bracket depth at the start of line i; a line that
	// starts inside brackets continues the statement before it.
	depthAt := make([]int, n+1)
	depth := 0
	for i, code := range lx.code {
		depthAt[i] = depth
		for k := 0; k < len(code); k++ {
			switch code[k] {
			case '(', '[', '{':
				depth++
			case ')', ']', '}':
				if depth > 0 {
					depth--
				}
			}
		}
	}
	depthAt[n] = depth
	isCode := func(i int) bool { return strings.TrimSpace(lx.code[i]) != "" && depthAt[i] == 0 }
	// extent returns the last line (index) of the statement starting at i:
	// every following line indented deeper, up to the last non-blank one.
	extent := func(i int) int {
		base := indentOf(lx.code[i])
		end := i
		for j := i + 1; j < n; j++ {
			if strings.TrimSpace(lx.code[j]) == "" && lx.comment[j] == "" {
				continue
			}
			if depthAt[j] > 0 {
				end = j
				continue
			}
			if strings.TrimSpace(lx.code[j]) == "" { // comment or docstring line
				if lx.doc[j] || indentOf(lx.lines[j]) > base {
					end = j
				}
				continue
			}
			if indentOf(lx.code[j]) <= base {
				break
			}
			end = j
		}
		return end
	}

	var out []Decl
	type open struct {
		indent int
		name   string
	}
	var stack []open
	decorStart := -1
	for i := 0; i < n; i++ {
		if !isCode(i) {
			continue
		}
		code := lx.code[i]
		trim := strings.TrimSpace(code)
		ind := indentOf(code)
		if strings.HasPrefix(trim, "@") {
			if decorStart == -1 {
				decorStart = i
			}
			continue
		}
		start := i
		if decorStart != -1 {
			start, decorStart = decorStart, -1
		}
		if m := pyDef.FindStringSubmatch(code); m != nil {
			for len(stack) > 0 && stack[len(stack)-1].indent >= ind {
				stack = stack[:len(stack)-1]
			}
			name := m[4]
			if len(stack) > 0 {
				name = stack[len(stack)-1].name + "." + name
			}
			kind := "func"
			display := name
			if m[3] == "class" {
				kind, display = "class", "class "+name
			} else if strings.HasPrefix(m[4], "test_") {
				kind = "test"
			}
			out = append(out, Decl{Name: display, Kind: kind, Named: true, Container: m[3] == "class", Start: start + 1, End: extent(i) + 1})
			stack = append(stack, open{ind, name})
			continue
		}
		if ind != 0 {
			continue
		}
		stack = stack[:0]
		switch {
		case pyImport.MatchString(trim):
			out = append(out, Decl{Kind: "import", Skip: true, Start: i + 1, End: extent(i) + 1})
		case pyAssign.MatchString(trim):
			out = append(out, Decl{Name: pyAssign.FindStringSubmatch(trim)[1], Kind: "var", Named: true, Start: i + 1, End: extent(i) + 1})
		default:
			out = append(out, Decl{Name: excerpt(lx.lines[i]), Kind: "statement", Start: i + 1, End: extent(i) + 1})
		}
		i = extent(i)
	}
	return out
}

var shFunc = regexp.MustCompile(`^(\s*)(?:function\s+([\w:.-]+)\s*(?:\(\s*\))?|([\w:.-]+)\s*\(\s*\))\s*(\{.*)?$`)

// shellDecls reads shell functions; everything else in a script is
// handled as lines and blocks.
func shellDecls(lx *lexed) []Decl {
	var out []Decl
	n := len(lx.code)
	for i := 0; i < n; i++ {
		m := shFunc.FindStringSubmatch(strings.TrimRight(lx.code[i], " \t\r"))
		if m == nil {
			continue
		}
		name := m[2] + m[3]
		end := i
		if !strings.HasSuffix(strings.TrimSpace(m[4]), "}") || m[4] == "" {
			for j := i + 1; j < n; j++ {
				t := strings.TrimRight(lx.code[j], " \t\r")
				if strings.TrimSpace(t) == "}" && indentOf(t) == indentOf(lx.code[i]) {
					end = j
					break
				}
			}
			if end == i {
				continue // no closing brace found: not read as a function
			}
		}
		out = append(out, Decl{Name: name + "()", Kind: "func", Named: true, Start: i + 1, End: end + 1})
		i = end
	}
	return out
}

var (
	sqlCreate = regexp.MustCompile(`(?i)^create\s+(?:or\s+replace\s+)?(?:(?:temp|temporary|unique|materialized|unlogged|global|local|recursive|virtual)\s+)*(table|view|function|procedure|index|trigger|type|schema|sequence|extension|policy|domain|role|aggregate|rule)\s+(?:concurrently\s+)?(?:if\s+not\s+exists\s+)?([\w."]+)`)
	sqlcName  = regexp.MustCompile(`--\s*name:\s*(\w+)`)
	sqlDollar = regexp.MustCompile(`\$\w*\$`)
)

// sqlDecls splits a SQL file into statements. CREATE statements are named
// after what they create, and sqlc queries after their "-- name:" line.
func sqlDecls(lx *lexed) []Decl {
	var out []Decl
	start := -1
	dollar := ""
	var text []string
	for i, code := range lx.code {
		trim := strings.TrimSpace(code)
		if start == -1 {
			if trim == "" {
				continue
			}
			start, text = i, nil
		}
		text = append(text, trim)
		ends := false
		rest := code
		for rest != "" {
			if dollar != "" {
				k := strings.Index(rest, dollar)
				if k < 0 {
					break
				}
				rest, dollar = rest[k+len(dollar):], ""
				continue
			}
			semi := strings.IndexByte(rest, ';')
			loc := sqlDollar.FindStringIndex(rest)
			if loc != nil && (semi < 0 || loc[0] < semi) {
				dollar = rest[loc[0]:loc[1]]
				rest = rest[loc[1]:]
				continue
			}
			if semi >= 0 {
				ends = true
			}
			break
		}
		if !ends {
			continue
		}
		out = append(out, sqlStatement(lx, start, i, strings.Join(text, " ")))
		start = -1
	}
	if start != -1 {
		out = append(out, sqlStatement(lx, start, len(lx.code)-1, strings.Join(text, " ")))
	}
	return out
}

func sqlStatement(lx *lexed, start, end int, text string) Decl {
	d := Decl{Name: excerpt(text), Kind: "statement", Start: start + 1, End: end + 1}
	if m := sqlCreate.FindStringSubmatch(text); m != nil {
		d.Name, d.Kind, d.Named = strings.ToLower(m[1])+" "+strings.Trim(m[2], `"`), strings.ToLower(m[1]), true
		return d
	}
	for j := start - 1; j >= 0 && lx.comment[j] != "" && strings.TrimSpace(lx.code[j]) == ""; j-- {
		if m := sqlcName.FindStringSubmatch(lx.comment[j]); m != nil {
			d.Name, d.Kind, d.Named = "query "+m[1], "query", true
			break
		}
	}
	return d
}

var vueSection = regexp.MustCompile(`^<(script|template|style)\b[^>]*>`)

// scanVue reads a single-file component: the script as TypeScript, the
// style as CSS, and the template as markup whose tags attach to the
// element below them. Each top-level block is itself a declaration, so a
// tag directly above <template> or <script> belongs to that whole block.
func scanVue(src string) ([]Decl, []rawTag, string) {
	lines := strings.Split(src, "\n")
	type section struct {
		name       string
		start, end int // line indexes of the opening and closing tag lines
	}
	var secs []section
	for i := 0; i < len(lines); i++ {
		m := vueSection.FindStringSubmatch(lines[i])
		if m == nil {
			continue
		}
		end := -1
		if strings.Contains(lines[i], "</"+m[1]+">") { // opened and closed on one line
			secs = append(secs, section{m[1], i, i})
			continue
		}
		for j := len(lines) - 1; j > i; j-- {
			if strings.HasPrefix(lines[j], "</"+m[1]+">") {
				end = j
				break
			}
		}
		if m[1] != "template" { // script and style do not nest: first close wins
			for j := i + 1; j < len(lines); j++ {
				if strings.HasPrefix(lines[j], "</"+m[1]+">") {
					end = j
					break
				}
			}
		}
		if end == -1 {
			return nil, lex(src, langTS).tags(), "the <" + m[1] + "> block is not closed"
		}
		secs = append(secs, section{m[1], i, end})
		i = end
	}

	only := func(keep func(sec *section, inside bool) bool) string {
		out := make([]string, len(lines))
		for i, l := range lines {
			var in *section
			inside := false
			for k := range secs {
				if i >= secs[k].start && i <= secs[k].end {
					in = &secs[k]
					inside = i > secs[k].start && i < secs[k].end
				}
			}
			if keep(in, inside) {
				out[i] = l
			}
		}
		return strings.Join(out, "\n")
	}

	var decls []Decl
	var raws []rawTag
	unsure := ""
	for _, s := range secs {
		decls = append(decls, Decl{Name: "<" + s.name + ">", Kind: "sfc-block", Named: true, Container: true, Start: s.start + 1, End: s.end + 1})
	}
	script := lex(only(func(s *section, inside bool) bool { return s != nil && s.name == "script" && inside }), langTS)
	for _, s := range secs {
		if s.name != "script" {
			continue
		}
		d, ok := braceRun(script, langTS, s.start+1, s.end, ctxTop, "")
		if !ok {
			unsure = "brackets do not balance in <script>"
		}
		decls = append(decls, d...)
	}
	raws = append(raws, script.tags()...)

	style := lex(only(func(s *section, inside bool) bool { return s != nil && s.name == "style" && inside }), langCSS)
	for _, s := range secs {
		if s.name == "style" {
			d, _ := braceRun(style, langCSS, s.start+1, s.end, ctxTop, "")
			decls = append(decls, d...)
		}
	}
	raws = append(raws, style.tags()...)

	markup := lexLines(only(func(s *section, inside bool) bool { return s == nil || s.name == "template" || !inside }), langHTML)
	for _, r := range markup.tags() {
		r.blockOnly = true
		raws = append(raws, r)
	}
	return decls, raws, unsure
}
