package links

import (
	"regexp"
	"sort"
	"strings"
)

// lexed is a source file split into what is code and what is comment.
type lexed struct {
	lines []string // the original lines
	// code holds each line with comments removed and string contents
	// blanked, so that braces and keywords found in it are real.
	code []string
	// comment holds the comment text found on each line ("" if none).
	comment []string
	// doc marks lines whose comment is a docstring: it documents the
	// declaration it is inside, never the code below it.
	doc []bool
}

// tags lists the tags found in comments.
func (lx *lexed) tags() []rawTag {
	var out []rawTag
	for i, c := range lx.comment {
		if c == "" {
			continue
		}
		for _, r := range findTags(c) {
			r.line = i + 1
			r.trailing = strings.TrimSpace(lx.code[i]) != ""
			r.docstring = lx.doc[i]
			end := i
			for end+1 < len(lx.comment) && lx.comment[end+1] != "" && strings.TrimSpace(lx.code[end+1]) == "" {
				end++
			}
			r.blockEnd = end + 1
			first := i
			for first > 0 && lx.comment[first-1] != "" && strings.TrimSpace(lx.code[first-1]) == "" {
				first--
			}
			r.blockStart = first + 1
			out = append(out, r)
		}
	}
	return out
}

func newLexed(src string) *lexed {
	lines := strings.Split(src, "\n")
	return &lexed{lines: lines, comment: make([]string, len(lines)), doc: make([]bool, len(lines))}
}

var jsRegexAfterWord = map[string]bool{"return": true, "typeof": true, "case": true, "in": true, "of": true, "delete": true, "void": true, "throw": true, "new": true, "else": true, "do": true, "yield": true, "await": true}

// lexer masks a source file: comments are moved to lexed.comment, string
// contents are blanked, and what is left in mask is code whose brackets
// and keywords are real.
type lexer struct {
	src  string
	lg   *language
	lx   *lexed
	mask []byte
	n    int
	// starts holds the offset of the first byte of each line.
	starts []int
	// dry is set while looking ahead: nothing is recorded or blanked.
	dry bool
	// inJSX is set while an outer JSX element is being read.
	inJSX bool
}

func newLexer(src string, lg *language) *lexer {
	z := &lexer{src: src, lg: lg, lx: newLexed(src), mask: []byte(src), n: len(src), starts: []int{0}}
	for i := 0; i < len(src); i++ {
		if src[i] == '\n' {
			z.starts = append(z.starts, i+1)
		}
	}
	return z
}

func (z *lexer) lineOf(off int) int {
	return sort.Search(len(z.starts), func(i int) bool { return z.starts[i] > off }) - 1
}

func (z *lexer) blank(a, b int) {
	if z.dry {
		return
	}
	for k := a; k < b && k < z.n; k++ {
		if z.mask[k] != '\n' {
			z.mask[k] = ' '
		}
	}
}

// comment records src[a:b] as comment text and removes it from the code.
func (z *lexer) comment(a, b int, doc bool) {
	if z.dry {
		return
	}
	if b > z.n {
		b = z.n
	}
	l := z.lineOf(a)
	for _, part := range strings.Split(z.src[a:b], "\n") {
		if strings.TrimSpace(part) == "" {
			part = " "
		}
		z.lx.comment[l] += part
		z.lx.doc[l] = doc
		l++
	}
	z.blank(a, b)
}

func (z *lexer) finish() *lexed {
	z.lx.code = strings.Split(string(z.mask), "\n")
	return z.lx
}

// lex walks a file of a language with real string and comment syntax.
func lex(src string, lg *language) *lexed {
	z := newLexer(src, lg)
	if lg.php {
		z.php()
	} else {
		z.run(0, 0)
	}
	return z.finish()
}

// run reads code from i. With closer 0 it reads to the end of the file;
// otherwise it stops at the closer ('}') that matches an opener before i,
// and returns its index (or the file's length when there is none).
func (z *lexer) run(i int, closer byte) int {
	src, lg, n := z.src, z.lg, z.n
	depth := 0
outer:
	for i < n {
		c := src[i]
		if c == '\n' {
			i++
			continue
		}
		if closer != 0 {
			switch c {
			case '{':
				depth++
			case closer:
				if depth == 0 {
					return i
				}
				depth--
			}
		}
		for _, m := range lg.line {
			if strings.HasPrefix(src[i:], m) {
				j := strings.IndexByte(src[i:], '\n')
				if j < 0 {
					j = n
				} else {
					j += i
				}
				z.comment(i, j, false)
				i = j
				continue outer
			}
		}
		for _, b := range lg.block {
			if strings.HasPrefix(src[i:], b[0]) {
				j := strings.Index(src[i+len(b[0]):], b[1])
				if j < 0 {
					j = n
				} else {
					j += i + len(b[0]) + len(b[1])
				}
				z.comment(i, j, false)
				i = j
				continue outer
			}
		}
		if lg.triple && (strings.HasPrefix(src[i:], `"""`) || strings.HasPrefix(src[i:], `'''`)) {
			q := src[i : i+3]
			j := strings.Index(src[i+3:], q)
			if j < 0 {
				j = n
			} else {
				j += i + 6
			}
			// A triple-quoted string that starts its line is a docstring.
			if strings.TrimSpace(string(z.mask[z.starts[z.lineOf(i)]:i])) == "" {
				z.comment(i, j, true)
			} else {
				z.blank(i+3, j-3)
			}
			i = j
			continue
		}
		if lg.c && c == '"' {
			// C++ raw string: R"delim( ... )delim", any prefix (u8R, LR).
			if j := rawStringEnd(src, i); j > 0 {
				z.blank(i+1, j-1)
				i = j
				continue
			}
		}
		if strings.IndexByte(lg.quotes, c) >= 0 {
			if c == '`' {
				j := skipBacktick(src, i, lg.js)
				z.blank(i+1, j-1)
				i = j
				continue
			}
			if c == '\'' && !lg.js && !lg.triple && lg.family != famSQL {
				// A digit separator (1'000) is not a quote.
				if lg.c && i > 0 && i+1 < n && isHexDigit(src[i-1]) && isHexDigit(src[i+1]) && numberBefore(src, i) {
					i++
					continue
				}
				// A char literal closes within a few bytes; anything else
				// (a Rust lifetime, an apostrophe) is not a string.
				j := closeQuote(src, i, 12)
				if j < 0 {
					i++
					continue
				}
				z.blank(i+1, j)
				i = j + 1
				continue
			}
			j := closeQuote(src, i, -1)
			if j < 0 {
				j = strings.IndexByte(src[i:], '\n')
				if j < 0 {
					j = n
				} else {
					j += i
				}
				z.blank(i+1, j)
				i = j
				continue
			}
			z.blank(i+1, j)
			i = j + 1
			continue
		}
		if lg.js && c == '/' && regexAllowed(z.mask, i) {
			if j := closeRegex(src, i); j > 0 {
				z.blank(i+1, j)
				i = j + 1
				continue
			}
		}
		if lg.jsx && c == '<' && z.jsxStarts(i) {
			if j := z.jsx(i); j > 0 {
				i = j
				continue
			}
		}
		i++
	}
	return n
}

func isHexDigit(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

// numberBefore reports whether the identifier-like run ending just before
// i starts with a digit, i.e. is a numeric literal.
func numberBefore(src string, i int) bool {
	k := i - 1
	for k >= 0 && (isIdent(src[k]) || src[k] == '\'') {
		k--
	}
	return k+1 < i && src[k+1] >= '0' && src[k+1] <= '9'
}

// rawStringEnd returns the index just past the C++ raw string whose
// opening quote is at i, or -1 when the quote does not open one.
func rawStringEnd(src string, i int) int {
	if i == 0 || src[i-1] != 'R' {
		return -1
	}
	open := strings.IndexByte(src[i:], '(')
	if open < 0 || open > 17 || strings.ContainsAny(src[i+1:i+open], " \\)\n\"") {
		return -1
	}
	closing := ")" + src[i+1:i+open] + "\""
	end := strings.Index(src[i+open:], closing)
	if end < 0 {
		return len(src)
	}
	return i + open + end + len(closing)
}

var jsxAfterWord = map[string]bool{"return": true, "default": true, "yield": true, "await": true, "case": true, "else": true}

// jsxStarts says whether the '<' at i opens a JSX element: it stands where
// an expression may start and is followed by a tag name or '>'.
func (z *lexer) jsxStarts(i int) bool {
	if i+1 >= z.n {
		return false
	}
	next := z.src[i+1]
	if !(next == '>' || next == '_' || next == '$' || (next >= 'a' && next <= 'z') || (next >= 'A' && next <= 'Z')) {
		return false
	}
	j := i - 1
	for j >= 0 && (z.mask[j] == ' ' || z.mask[j] == '\t' || z.mask[j] == '\n' || z.mask[j] == '\r') {
		j--
	}
	switch {
	case j < 0:
	case isIdent(z.mask[j]):
		k := j
		for k >= 0 && isIdent(z.mask[k]) {
			k--
		}
		if !jsxAfterWord[string(z.mask[k+1:j+1])] {
			return false
		}
	case z.mask[j] == '>':
		if j == 0 || z.mask[j-1] != '=' {
			return false
		}
	case strings.IndexByte("(,=:[!&|?{", z.mask[j]) < 0:
		return false
	}
	// In TypeScript "<T,>(x) => x" and "<T extends U>(x) => x" are type
	// parameters, not elements.
	k := i + 1
	for k < z.n && (isIdent(z.src[k]) || z.src[k] == '.' || z.src[k] == '-' || z.src[k] == ':') {
		k++
	}
	for k < z.n && (z.src[k] == ' ' || z.src[k] == '\t') {
		k++
	}
	if k < z.n && (z.src[k] == ',' || z.src[k] == '=' || strings.HasPrefix(z.src[k:], "extends ")) {
		return false
	}
	return true
}

// jsx reads the JSX element that opens at i and returns the index just
// past it, or -1 when what follows is not a complete element. The element
// is replaced in the code by "(" ... ")" so that a statement holding it
// stays one statement; expressions in braces inside it are read as code,
// so comments in them are found.
func (z *lexer) jsx(i int) int {
	if z.inJSX {
		return z.jsxElement(i)
	}
	z.inJSX = true
	was := z.dry
	z.dry = true
	end := z.jsxElement(i)
	z.dry = was
	if end > 0 {
		end = z.jsxElement(i)
		if !z.dry {
			z.mask[i], z.mask[end-1] = '(', ')'
		}
	}
	z.inJSX = false
	return end
}

func (z *lexer) jsxElement(i int) int {
	src, n := z.src, z.n
	j := i + 1
	if j < n && src[j] != '>' {
		for j < n && (isIdent(src[j]) || src[j] == '.' || src[j] == '-' || src[j] == ':') {
			j++
		}
		if j == i+1 {
			return -1
		}
	}
	// Attributes, up to '>' or '/>'.
	seg := i
	for {
		if j >= n {
			return -1
		}
		switch c := src[j]; {
		case c == '/' && j+1 < n && src[j+1] == '>':
			z.blank(seg, j+2)
			return j + 2
		case c == '>':
			j++
			z.blank(seg, j)
			goto children
		case c == '{':
			z.blank(seg, j)
			k := z.run(j+1, '}')
			if k >= n {
				return -1
			}
			j = k + 1
			seg = j
		case c == '"' || c == '\'':
			k := strings.IndexByte(src[j+1:], c)
			if k < 0 {
				return -1
			}
			j += k + 2
		case c == '<':
			return -1
		default:
			j++
		}
	}
children:
	seg = j
	for {
		if j >= n {
			return -1
		}
		switch c := src[j]; {
		case c == '{':
			z.blank(seg, j)
			k := z.run(j+1, '}')
			if k >= n {
				return -1
			}
			j = k + 1
			seg = j
		case c == '<' && j+1 < n && src[j+1] == '/':
			k := strings.IndexByte(src[j:], '>')
			if k < 0 {
				return -1
			}
			z.blank(seg, j+k+1)
			return j + k + 1
		case c == '<':
			z.blank(seg, j)
			k := z.jsxElement(j)
			if k < 0 {
				return -1
			}
			j = k
			seg = j
		default:
			j++
		}
	}
}

// php reads a PHP file: text outside <?php ... ?> is markup, and inside it
// strings may span lines, '#' starts a comment unless it opens an
// attribute, and <<<ID starts a heredoc.
func (z *lexer) php() {
	src, n := z.src, z.n
	i := 0
	for i < n {
		// Markup, up to the next opening tag. HTML comments in it are
		// kept as comments so that a tag written there is found.
		k := strings.Index(src[i:], "<?")
		end := n
		if k >= 0 {
			end = i + k
		}
		for i < end {
			c := strings.Index(src[i:end], "<!--")
			if c < 0 {
				break
			}
			z.blank(i, i+c)
			stop := strings.Index(src[i+c:end], "-->")
			if stop < 0 {
				stop = end - i - c
			} else {
				stop += 3
			}
			z.comment(i+c, i+c+stop, false)
			i += c + stop
		}
		z.blank(i, end)
		if k < 0 {
			return
		}
		i = end
		open := 2
		if len(src) >= i+5 && strings.EqualFold(src[i+2:i+5], "php") {
			open = 5
		} else if i+2 < n && src[i+2] == '=' {
			open = 3
		}
		z.blank(i, i+open)
		i = z.phpCode(i + open)
	}
}

// phpCode reads PHP code from i to the closing "?>" and returns the index
// just past it (or the file's length).
func (z *lexer) phpCode(i int) int {
	src, n := z.src, z.n
	for i < n {
		c := src[i]
		switch {
		case c == '?' && i+1 < n && src[i+1] == '>':
			// "?>" ends a statement like ';' does.
			z.blank(i, i+2)
			if !z.dry {
				k := i - 1
				for k >= 0 && (z.mask[k] == ' ' || z.mask[k] == '\t' || z.mask[k] == '\n' || z.mask[k] == '\r') {
					k--
				}
				if k >= 0 && strings.IndexByte(";{}:", z.mask[k]) < 0 {
					z.mask[i] = ';'
				}
			}
			return i + 2
		case (c == '/' && i+1 < n && src[i+1] == '/') || (c == '#' && !(i+1 < n && src[i+1] == '[')):
			j := n
			if k := strings.IndexByte(src[i:], '\n'); k >= 0 {
				j = i + k
			}
			if k := strings.Index(src[i:j], "?>"); k >= 0 {
				j = i + k
			}
			z.comment(i, j, false)
			i = j
		case c == '/' && i+1 < n && src[i+1] == '*':
			j := n
			if k := strings.Index(src[i+2:], "*/"); k >= 0 {
				j = i + k + 4
			}
			z.comment(i, j, false)
			i = j
		case c == '\'' || c == '"' || c == '`':
			j := i + 1
			for j < n && src[j] != c {
				if src[j] == '\\' {
					j++
				}
				j++
			}
			z.blank(i+1, j)
			i = j + 1
		case c == '<' && strings.HasPrefix(src[i:], "<<<"):
			j := phpHeredocEnd(src, i)
			if j < 0 {
				i += 3
				continue
			}
			z.blank(i, j)
			if !z.dry {
				z.mask[i] = '0' // the string's value, so the statement reads on
			}
			i = j
		default:
			i++
		}
	}
	return n
}

var phpHeredocOpen = regexp.MustCompile(`^<<<[ \t]*(["']?)([A-Za-z_][A-Za-z0-9_]*)(["']?)[ \t]*\r?\n`)

// phpHeredocEnd returns the index just past the closing identifier of the
// heredoc or nowdoc that opens at i, or -1 when i does not open one.
func phpHeredocEnd(src string, i int) int {
	m := phpHeredocOpen.FindStringSubmatch(src[i:min(len(src), i+200)])
	if m == nil {
		return -1
	}
	id := m[2]
	pos := i + len(m[0])
	for pos <= len(src) {
		end := len(src)
		if k := strings.IndexByte(src[pos:], '\n'); k >= 0 {
			end = pos + k
		}
		line := strings.TrimLeft(src[pos:end], " \t")
		if strings.HasPrefix(line, id) && (len(line) == len(id) || !isIdent(line[len(id)])) {
			return end - len(line) + len(id)
		}
		if end == len(src) {
			break
		}
		pos = end + 1
	}
	return len(src)
}

// closeQuote returns the index of the quote that closes the one at i, on
// the same line and within max bytes (-1: no limit), or -1.
func closeQuote(src string, i, max int) int {
	q := src[i]
	for j := i + 1; j < len(src); j++ {
		if max >= 0 && j-i > max {
			return -1
		}
		switch src[j] {
		case '\\':
			j++
		case '\n':
			return -1
		case q:
			return j
		}
	}
	return -1
}

// skipBacktick returns the index just past the backtick string that opens
// at i. With template true, ${ ... } expressions are stepped over.
func skipBacktick(src string, i int, template bool) int {
	n := len(src)
	for j := i + 1; j < n; j++ {
		switch {
		case src[j] == '\\' && template:
			j++
		case src[j] == '`':
			return j + 1
		case template && src[j] == '$' && j+1 < n && src[j+1] == '{':
			depth := 1
			j += 2
			for j < n && depth > 0 {
				switch src[j] {
				case '{':
					depth++
				case '}':
					depth--
				case '`':
					j = skipBacktick(src, j, true) - 1
				case '\'', '"':
					if k := closeQuote(src, j, -1); k > 0 {
						j = k
					}
				}
				j++
			}
			j--
		}
	}
	return n
}

func isIdent(c byte) bool {
	return c == '_' || c == '$' || (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

// regexAllowed says whether a '/' at i starts a regular expression, judged
// from the code before it.
func regexAllowed(mask []byte, i int) bool {
	j := i - 1
	for j >= 0 && (mask[j] == ' ' || mask[j] == '\t') {
		j--
	}
	if j < 0 || mask[j] == '\n' {
		return true
	}
	if isIdent(mask[j]) {
		k := j
		for k >= 0 && isIdent(mask[k]) {
			k--
		}
		return jsRegexAfterWord[string(mask[k+1:j+1])]
	}
	return strings.IndexByte("(,=:[!&|?{};+-*%<>~^", mask[j]) >= 0
}

func closeRegex(src string, i int) int {
	inClass := false
	for j := i + 1; j < len(src); j++ {
		switch src[j] {
		case '\\':
			j++
		case '\n':
			return -1
		case '[':
			inClass = true
		case ']':
			inClass = false
		case '/':
			if !inClass {
				return j
			}
		}
	}
	return -1
}

var (
	lineTagRegex = regexp.MustCompile(`(^|\s)(#|//|--|;|%)\s*@(spec|test)-link`)
)

// lexLines reads a file line by line, for languages where a full lexer is
// not worth it: a line is a comment when it starts with a comment marker,
// and a tag may also trail code when a marker stands right before it.
func lexLines(src string, lg *language) *lexed {
	lx := newLexed(src)
	lx.code = make([]string, len(lx.lines))
	inBlock := ""
	for i, l := range lx.lines {
		trim := strings.TrimSpace(l)
		if inBlock != "" {
			lx.comment[i] = l + " "
			if strings.Contains(l, inBlock) {
				inBlock = ""
			}
			continue
		}
		isComment := false
		for _, m := range lg.line {
			if strings.HasPrefix(trim, m) && !(i == 0 && strings.HasPrefix(trim, "#!")) {
				isComment = true
			}
		}
		for _, b := range lg.block {
			if strings.HasPrefix(trim, b[0]) {
				isComment = true
				if !strings.Contains(trim[len(b[0]):], b[1]) {
					inBlock = b[1]
				}
			}
		}
		if isComment {
			lx.comment[i] = l + " "
			continue
		}
		lx.code[i] = l
		if loc := lineTagRegex.FindStringIndex(l); loc != nil && len(lg.line) > 0 {
			lx.comment[i] = l[loc[0]:]
			lx.code[i] = l[:loc[0]]
		} else if k := strings.Index(l, "<!--"); k >= 0 && len(findTags(l[k:])) > 0 {
			lx.comment[i] = l[k:]
			lx.code[i] = l[:k]
		}
	}
	return lx
}
