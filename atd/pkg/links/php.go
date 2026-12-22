package links

import (
	"regexp"
	"strings"
)

// This file names the declarations of a PHP file, one statement at a time.
// The lexer has already removed markup outside <?php ... ?>, comments,
// strings and heredocs.

var (
	phpAttr      = regexp.MustCompile(`^#\[[^\]]*\]\s*`)
	phpImport    = regexp.MustCompile(`(?i)^(declare\s*\(|namespace\s+[\w\\]+\s*;|use\b|require(_once)?\b|include(_once)?\b)`)
	phpNamespace = regexp.MustCompile(`(?i)^namespace\b[^;{]*\{`)
	phpMods      = regexp.MustCompile(`(?i)^(abstract|final|public|protected|private|static|readonly|var)\s+`)
	phpClass     = regexp.MustCompile(`(?i)^(class|interface|trait|enum)\s+(\w+)`)
	phpFunc      = regexp.MustCompile(`(?i)^function\s*&?\s*(\w+)\s*\(`)
	phpConst     = regexp.MustCompile(`(?i)^const\s+(?:[\w\\|?]+\s+)?(\w+)\s*=`)
	phpProp      = regexp.MustCompile(`^(?:[\w\\|?&()]+\s+)?(\$\w+)`)
	phpCase      = regexp.MustCompile(`(?i)^case\s+(\w+)`)
	phpDefine    = regexp.MustCompile(`(?i)^define\s*\(`)
	phpTest      = regexp.MustCompile(`^(it|test|describe)\s*\(`)
	phpGuard     = regexp.MustCompile(`(?i)^if\s*\(.*\)\s*\{`)
)

func classifyPHP(ctx int, prefix, text string, lx *lexed, start, end int) (Decl, int, string) {
	t := text
	for phpAttr.MatchString(t) {
		t = t[len(phpAttr.FindString(t)):]
	}
	if phpNamespace.MatchString(t) {
		return Decl{Kind: "namespace", Skip: true}, ctxTop, prefix
	}
	if phpImport.MatchString(t) {
		return Decl{Kind: "import", Skip: true}, -1, ""
	}
	modified := false
	for phpMods.MatchString(t) {
		t = t[len(phpMods.FindString(t)):]
		modified = true
	}
	if m := phpClass.FindStringSubmatch(t); m != nil {
		d := Decl{Name: strings.ToLower(m[1]) + " " + m[2], Kind: "class", Named: true}
		if strings.Contains(t, "{") {
			return d, ctxMember, m[2] + "::"
		}
		return d, -1, ""
	}
	if m := phpFunc.FindStringSubmatch(t); m != nil {
		if ctx == ctxMember {
			return Decl{Name: prefix + m[1], Kind: "method", Named: true}, -1, ""
		}
		return Decl{Name: m[1], Kind: "func", Named: true}, -1, ""
	}
	if m := phpConst.FindStringSubmatch(t); m != nil {
		name := m[1]
		if ctx == ctxMember {
			name = prefix + name
		}
		return Decl{Name: name, Kind: "const", Named: true}, -1, ""
	}
	if ctx == ctxMember {
		if m := phpCase.FindStringSubmatch(t); m != nil {
			return Decl{Name: prefix + m[1], Kind: "case", Named: true}, -1, ""
		}
		if m := phpProp.FindStringSubmatch(t); m != nil && modified {
			return Decl{Name: prefix + m[1], Kind: "field", Named: true}, -1, ""
		}
		return Decl{}, -1, ""
	}
	// if (!function_exists('f')) { function f() {} }: the guard is read
	// through, so that what it declares is found.
	if phpGuard.MatchString(t) && !strings.Contains(t, "else") {
		return Decl{}, ctxTop, prefix
	}
	orig := strings.Join(lx.lines[start:end+1], "\n")
	if phpDefine.MatchString(t) {
		if name := firstString(orig); name != "" {
			return Decl{Name: name, Kind: "const", Named: true}, -1, ""
		}
	}
	// Pest: test('title', fn), it('title', fn), describe('group', fn).
	if m := phpTest.FindStringSubmatch(t); m != nil {
		if title := firstString(orig); title != "" {
			if m[1] == "describe" {
				return Decl{Name: "suite: " + suitePath(prefix, title), Kind: "suite", Named: true}, ctxSuite, suitePath(prefix, title) + " › "
			}
			return Decl{Name: "test: " + suitePath(prefix, title), Kind: "test", Named: true}, -1, ""
		}
	}
	return Decl{}, -1, ""
}
