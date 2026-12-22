package links

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var wantMarker = regexp.MustCompile(`want: (.*?)\s*(\*/\}?|-->)?\s*$`)

// The files under testdata/lang are real-shaped sources in the languages
// atd is mostly used on (TypeScript and JavaScript with JSX, Vue, PHP, C
// and C++). Every tag in them says, on its own line after "want:", the
// declaration it must be read as belonging to ("block" for a statement
// that declares nothing, "FILE-WIDE" for a tag attached to nothing).
//
// The files spell their tags "@link-spec" and "@link-test", and the test
// turns them into real tags when it loads a file: written as real tags
// they would be read as links of this repository's own code, to atoms
// that do not exist.
//
// @test-link [[specification_atd_link_placement]]
func TestLanguageFiles(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("testdata", "lang", "*"))
	if err != nil || len(files) < 10 {
		t.Fatalf("testdata/lang: %v, %d files", err, len(files))
	}
	for _, path := range files {
		content := langFile(t, path)
		name := filepath.Base(path)
		fs := ScanFile("src/"+name, content, Options{})
		if fs.Unsure != "" {
			t.Errorf("%s: could not be read: %s", name, fs.Unsure)
			continue
		}
		lines := strings.Split(string(content), "\n")
		if len(fs.Tags) == 0 {
			t.Errorf("%s: no tag found", name)
		}
		found := 0
		for _, l := range lines {
			if strings.Contains(l, "want: ") && strings.Contains(l, "-link [[") {
				found++
			}
		}
		if found != len(fs.Tags) {
			t.Errorf("%s: %d tags written, %d read", name, found, len(fs.Tags))
		}
		for _, tag := range fs.Tags {
			m := wantMarker.FindStringSubmatch(lines[tag.Line-1])
			if m == nil {
				t.Errorf("%s:%d: tag without a want: marker", name, tag.Line)
				continue
			}
			got := tag.Where()
			switch tag.Scope {
			case ScopeBlock, ScopeLine:
				got = "block"
			}
			if got != m[1] {
				t.Errorf("%s:%d: read as %q, want %q", name, tag.Line, got, m[1])
			}
		}
	}
}

func langFile(t *testing.T, path string) []byte {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	s := strings.ReplaceAll(string(content), "@link-spec [[", "@spec-link [[")
	return []byte(strings.ReplaceAll(s, "@link-test [[", "@test-link [["))
}

// Test files are told from their names in the conventions of each language.
//
// @test-link [[specification_atd_link_placement]]
func TestIsTestPath(t *testing.T) {
	for path, want := range map[string]bool{
		"src/UserTest.php": true, "tests/Feature/Login.php": true, "src/User.php": false,
		"src/grid_test.cpp": true, "src/GridTest.cpp": true, "src/grid.cpp": false, "src/Contest.php": false,
		"web/a.test.tsx": true, "web/a.spec.js": true, "web/__tests__/a.jsx": true, "web/latest.ts": false,
	} {
		if got := IsTestPath(path); got != want {
			t.Errorf("IsTestPath(%q) = %v, want %v", path, got, want)
		}
	}
}

// Lexer details that decide whether a C++, PHP or JSX file can be read.
//
// @test-link [[specification_atd_link_placement]]
func TestLexerHardCases(t *testing.T) {
	cases := map[string]string{
		"raw.cpp":   "// @spec-link [[x]]\nint f() { const char* s = R\"x(a { \" )\" { )x\"; return 1'000 + '{'; }\n// @spec-link [[y]]\nint g() { return 0; }\n",
		"split.c":   "// @spec-link [[x]]\nint f(int a) {\n#ifdef A\n  if (a) {\n#else\n  if (!a) {\n#endif\n    a++;\n  }\n  return a;\n}\n// @spec-link [[y]]\nint g(void) { return 0; }\n",
		"doc.php":   "<?php\n// @spec-link [[x]]\nfunction f() {\n  $s = <<<EOT\n  } } ' \" {\n  EOT;\n  return \"{$s} }\";\n}\n?>\n<p>it's { markup</p>\n<?php\n// @spec-link [[y]]\nfunction g() {}\n",
		"text.jsx":  "// @spec-link [[x]]\nexport function F() {\n  return <p title=\"a}\">it's {1} } text</p>;\n}\n// @spec-link [[y]]\nexport const G = () => <br />;\n",
		"less.tsx":  "// @spec-link [[x]]\nexport const f = <T,>(a: T) => a < 1 ? 2 : 3;\n// @spec-link [[y]]\nexport function g(a: number, b: number) { return a < b && b > a; }\n",
		"regex.js":  "// @spec-link [[x]]\nfunction f(s) { return s.replace(/[{'\"]/g, '') / 2; }\n// @spec-link [[y]]\nfunction g() {}\n",
		"attr.php":  "<?php\n# a hash comment with a brace {\n// @spec-link [[x]]\n#[Route('/x/{id}')]\nfunction f() {}\n// @spec-link [[y]]\nfunction g() {}\n",
		"macro.cpp": "// @spec-link [[x]]\nclass A {\n  Q_OBJECT\npublic:\n  // @spec-link [[y]]\n  void g();\n};\n",
	}
	want := map[string]string{
		"raw.cpp": "x=f | y=g", "split.c": "x=f | y=g", "doc.php": "x=f | y=g", "text.jsx": "x=F | y=G",
		"less.tsx": "x=f | y=g", "regex.js": "x=f | y=g", "attr.php": "x=f | y=g", "macro.cpp": "x=class A | y=A::g",
	}
	for file, src := range cases {
		check(t, file, src, want[file])
	}
}

// Members are found by the names people type, in either spelling.
//
// @test-link [[service_atd_links_add]]
func TestFindDeclMemberNames(t *testing.T) {
	hpp := langFile(t, filepath.Join("testdata", "lang", "grid.hpp"))
	php := langFile(t, filepath.Join("testdata", "lang", "service.php"))
	for _, c := range []struct {
		file    string
		content []byte
		target  string
		want    string
	}{
		{"grid.hpp", hpp, "Grid::at", "Grid::at"},
		{"grid.hpp", hpp, "at", "Grid::at"},
		{"grid.hpp", hpp, "Grid.at", "Grid::at"},
		{"grid.hpp", hpp, "operator[]", "Grid::operator[]"},
		{"grid.hpp", hpp, "Grid", "class Grid"},
		{"grid.hpp", hpp, "~Grid", "Grid::~Grid"},
		{"service.php", php, "place", "OrderService::place"},
		{"service.php", php, "OrderService.stat", "OrderService::stat"},
		{"service.php", php, "$repo", "OrderService::$repo"},
		{"service.php", php, "Status", "enum Status"},
	} {
		fs := ScanFile(c.file, c.content, Options{})
		i, err := FindDecl(fs, c.target)
		if err != nil {
			t.Errorf("%s:%s: %v", c.file, c.target, err)
			continue
		}
		if fs.Decls[i].Name != c.want {
			t.Errorf("%s:%s found %q, want %q", c.file, c.target, fs.Decls[i].Name, c.want)
		}
	}
}
