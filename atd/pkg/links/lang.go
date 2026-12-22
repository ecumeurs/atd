package links

import (
	"bytes"
	"path/filepath"
	"strings"
)

const (
	famGo = iota
	famBrace
	famPython
	famShell
	famSQL
	famVue
	famBlock
)

// language describes how to find comments and declarations in one kind of
// file.
type language struct {
	name   string
	family int
	line   []string    // line-comment markers
	block  [][2]string // block-comment delimiters
	quotes string      // characters that open a string
	// js enables regex literals and template strings; c enables the
	// preprocessor and short char literals; triple enables Python's
	// triple-quoted strings.
	js, c, triple bool
	// jsx enables JSX elements in a JavaScript-family file; php selects
	// the PHP reader (inline markup, heredocs, '#' comments).
	jsx, php bool
	// lead is the comment text `atd links add` writes: "//", "#", "--",
	// or an open/close pair for languages with block comments only.
	lead, trail string
}

var (
	langGo     = &language{name: "go", family: famGo, lead: "//"}
	langTS     = &language{name: "ts", family: famBrace, line: []string{"//"}, block: [][2]string{{"/*", "*/"}}, quotes: "\"'`", js: true, lead: "//"}
	langTSX    = &language{name: "tsx", family: famBrace, line: []string{"//"}, block: [][2]string{{"/*", "*/"}}, quotes: "\"'`", js: true, jsx: true, lead: "//"}
	langJS     = &language{name: "js", family: famBrace, line: []string{"//"}, block: [][2]string{{"/*", "*/"}}, quotes: "\"'`", js: true, jsx: true, lead: "//"}
	langC      = &language{name: "c", family: famBrace, line: []string{"//"}, block: [][2]string{{"/*", "*/"}}, quotes: "\"'", c: true, lead: "//"}
	langCPP    = &language{name: "c++", family: famBrace, line: []string{"//"}, block: [][2]string{{"/*", "*/"}}, quotes: "\"'", c: true, lead: "//"}
	langBraces = &language{name: "c-like", family: famBrace, line: []string{"//"}, block: [][2]string{{"/*", "*/"}}, quotes: "\"'", lead: "//"}
	langPHP    = &language{name: "php", family: famBrace, line: []string{"//", "#"}, block: [][2]string{{"/*", "*/"}}, quotes: "\"'", php: true, lead: "//"}
	langCSS    = &language{name: "css", family: famBrace, block: [][2]string{{"/*", "*/"}}, quotes: "\"'", lead: "/*", trail: "*/"}
	langPy     = &language{name: "python", family: famPython, line: []string{"#"}, quotes: "\"'", triple: true, lead: "#"}
	langSh     = &language{name: "shell", family: famShell, line: []string{"#"}, lead: "#"}
	langSQL    = &language{name: "sql", family: famSQL, line: []string{"--"}, block: [][2]string{{"/*", "*/"}}, quotes: "'", lead: "--"}
	langVue    = &language{name: "vue", family: famVue, lead: "//"}
	langHash   = &language{name: "config", family: famBlock, line: []string{"#"}, lead: "#"}
	langHTML   = &language{name: "markup", family: famBlock, block: [][2]string{{"<!--", "-->"}}, lead: "<!--", trail: "-->"}
	langAny    = &language{name: "text", family: famBlock, line: []string{"#", "//", "--", ";", "%"}, block: [][2]string{{"/*", "*/"}, {"<!--", "-->"}}, lead: "#"}
)

var byExt = map[string]*language{
	".go": langGo,
	".ts": langTS, ".tsx": langTSX, ".mts": langTS, ".cts": langTS,
	".js": langJS, ".jsx": langJS, ".mjs": langJS, ".cjs": langJS,
	".vue": langVue,
	".c":   langC, ".h": langC,
	".cpp": langCPP, ".hpp": langCPP, ".cc": langCPP, ".hh": langCPP, ".cxx": langCPP, ".hxx": langCPP, ".ipp": langCPP, ".inl": langCPP, ".tpp": langCPP,
	".phtml": langPHP,
	".java":  langBraces, ".cs": langBraces, ".kt": langBraces, ".kts": langBraces, ".swift": langBraces,
	".scala": langBraces, ".rs": langBraces, ".dart": langBraces, ".proto": langBraces,
	".php": langPHP,
	".css": langCSS, ".scss": langCSS, ".less": langCSS,
	".py": langPy, ".pyi": langPy,
	".sh": langSh, ".bash": langSh, ".zsh": langSh, ".bats": langSh,
	".sql":  langSQL,
	".yaml": langHash, ".yml": langHash, ".toml": langHash, ".mk": langHash, ".rb": langHash,
	".ini": langHash, ".cfg": langHash, ".conf": langHash, ".tf": langHash, ".nix": langHash,
	".html": langHTML, ".htm": langHTML, ".xml": langHTML, ".svg": langHTML,
}

// notSource lists extensions that are never read for tags: prose that
// quotes tags as examples, data without comments, and binaries.
var notSource = map[string]bool{
	".md": true, ".markdown": true, ".txt": true, ".rst": true, ".adoc": true,
	".json": true, ".ndjson": true, ".jsonl": true, ".lock": true, ".sum": true, ".mod": true, ".csv": true, ".tsv": true, ".log": true,
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".ico": true, ".webp": true, ".bmp": true, ".pdf": true,
	".zip": true, ".gz": true, ".tar": true, ".tgz": true, ".bz2": true, ".xz": true, ".7z": true,
	".woff": true, ".woff2": true, ".ttf": true, ".otf": true, ".eot": true,
	".exe": true, ".dll": true, ".so": true, ".a": true, ".o": true, ".bin": true, ".elf": true, ".nds": true, ".pyc": true,
	".wav": true, ".mp3": true, ".ogg": true, ".mp4": true, ".db": true, ".sqlite": true, ".map": true, ".prompt": true, ".result": true,
}

// Scannable reports whether a file is read for tags. Source files of any
// language are; prose, data and binaries are not.
func Scannable(rel string) bool {
	base := filepath.Base(rel)
	if strings.HasSuffix(base, ".atom.md") {
		return false
	}
	return !notSource[strings.ToLower(filepath.Ext(base))]
}

func languageFor(rel string, content []byte) *language {
	base := filepath.Base(rel)
	ext := strings.ToLower(filepath.Ext(base))
	if l, ok := byExt[ext]; ok {
		return l
	}
	lower := strings.ToLower(base)
	switch {
	case lower == "dockerfile" || strings.HasPrefix(lower, "dockerfile.") || strings.HasSuffix(lower, ".dockerfile"),
		lower == "makefile" || lower == "gnumakefile" || lower == "justfile" || lower == "rakefile" || lower == "gemfile",
		strings.HasPrefix(lower, ".env"), lower == ".gitignore", lower == ".dockerignore":
		return langHash
	}
	if bytes.HasPrefix(content, []byte("#!")) {
		first := content
		if i := bytes.IndexByte(content, '\n'); i >= 0 {
			first = content[:i]
		}
		switch {
		case bytes.Contains(first, []byte("python")):
			return langPy
		case bytes.Contains(first, []byte("node")):
			return langJS
		case bytes.Contains(first, []byte("php")):
			return langPHP
		case bytes.Contains(first, []byte("sh")):
			return langSh
		}
		return langHash
	}
	return langAny
}

// LanguageName returns the name of the language a path is read as.
func LanguageName(rel string, content []byte) string { return languageFor(rel, content).name }
