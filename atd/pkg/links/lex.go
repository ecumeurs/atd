package links

import (
	"regexp"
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
		for _, m := range tagRegex.FindAllStringSubmatch(c, -1) {
			r := rawTag{kind: m[1], id: m[2], line: i + 1}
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

// lex walks a file of a language with real string and comment syntax.
func lex(src string, lg *language) *lexed {
	lx := newLexed(src)
	mask := []byte(src)
	n := len(src)
	line := 0
	blank := func(a, b int) {
		for k := a; k < b && k < n; k++ {
			if mask[k] != '\n' {
				mask[k] = ' '
			}
		}
	}
	addComment := func(a, b int, doc bool) {
		l := line
		for _, part := range strings.Split(src[a:b], "\n") {
			if strings.TrimSpace(part) == "" {
				part = " "
			}
			lx.comment[l] += part
			lx.doc[l] = doc
			l++
		}
	}
	lineStart := 0
	i := 0
outer:
	for i < n {
		c := src[i]
		if c == '\n' {
			line++
			i++
			lineStart = i
			continue
		}
		for _, m := range lg.line {
			if strings.HasPrefix(src[i:], m) {
				j := strings.IndexByte(src[i:], '\n')
				if j < 0 {
					j = n
				} else {
					j += i
				}
				addComment(i, j, false)
				blank(i, j)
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
				addComment(i, j, false)
				blank(i, j)
				line += strings.Count(src[i:j], "\n")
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
			if strings.TrimSpace(string(mask[lineStart:i])) == "" {
				addComment(i, j, true)
				blank(i, j)
			} else {
				blank(i+3, j-3)
			}
			line += strings.Count(src[i:j], "\n")
			i = j
			continue
		}
		if strings.IndexByte(lg.quotes, c) >= 0 {
			if c == '`' {
				j := skipBacktick(src, i, lg.js)
				blank(i+1, j-1)
				line += strings.Count(src[i:j], "\n")
				i = j
				continue
			}
			if c == '\'' && !lg.js && !lg.triple && lg.family != famSQL {
				// A char literal closes within a few bytes; anything else
				// (a Rust lifetime, an apostrophe) is not a string.
				j := closeQuote(src, i, 12)
				if j < 0 {
					i++
					continue
				}
				blank(i+1, j)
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
				blank(i+1, j)
				i = j
				continue
			}
			blank(i+1, j)
			i = j + 1
			continue
		}
		if lg.js && c == '/' && regexAllowed(mask, i) {
			if j := closeRegex(src, i); j > 0 {
				blank(i+1, j)
				i = j + 1
				continue
			}
		}
		i++
	}
	lx.code = strings.Split(string(mask), "\n")
	return lx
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
		} else if k := strings.Index(l, "<!--"); k >= 0 && tagRegex.MatchString(l[k:]) {
			lx.comment[i] = l[k:]
			lx.code[i] = l[:k]
		}
	}
	return lx
}
