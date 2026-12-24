package guards

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const importList = "internal/guards/imports-allowed.txt"

var (
	readers = []string{"pkg/links", "pkg/atom", "pkg/workspace", "config"}
	graph   = append([]string{"pkg/exploration"}, readers...)
	models  = []string{"pkg/ollama", "pkg/prompt"}
	search  = []string{"pkg/store", "pkg/cosine"}
)

// allowed is what each package may import: packages of this module from its
// root, and from outside it the third-party modules, the network and databases.
// A package the table lacks may import none of these. The direction is that of
// specs/design.md, section 1.
var allowed = map[string][]string{
	"cmd/atd": {"cmd/atd/cmd"},
	"cmd/atd/cmd": slices.Concat([]string{"pkg/indexer", "pkg/coverage", "pkg/rename", "github.com/spf13/cobra"},
		graph, models),

	"pkg/indexer":     slices.Concat(graph, models, search),
	"pkg/coverage":    graph,
	"pkg/rename":      graph,
	"pkg/exploration": readers,

	"pkg/links":     nil,
	"pkg/atom":      {"config"},
	"pkg/workspace": {"config"},
	"config":        nil,

	"pkg/ollama": {"config", "net", "net/http"},
	"pkg/prompt": nil,
	"pkg/store":  {"database/sql", "github.com/mattn/go-sqlite3"},
	"pkg/cosine": nil,

	"pkg/testutil":              {"config", "pkg/workspace"},
	"pkg/testutil/fakeprovider": {"config", "pkg/ollama", "pkg/testutil"},
	"pkg/dogfood":               nil,
	"internal/guards":           nil,
}

type edge struct{ importer, imported string }

// readImportList maps each listed exception to the chunk that removes it.
func readImportList(path string) (map[edge]int, error) {
	lines, err := listLines(path)
	if err != nil {
		return nil, err
	}
	out := map[edge]int{}
	for _, f := range lines {
		bad := fmt.Errorf("%s: want \"<importer> <imported> chunk <n>\" once, got %q", filepath.Base(path), strings.Join(f, " "))
		if len(f) != 4 || f[2] != "chunk" {
			return nil, bad
		}
		chunk, err := strconv.Atoi(f[3])
		if _, twice := out[edge{f[0], f[1]}]; twice || err != nil {
			return nil, bad
		}
		out[edge{f[0], f[1]}] = chunk
	}
	return out, nil
}

// restricted returns the name the table knows an import by, or false for one
// that any package may have.
func restricted(module, path string) (string, bool) {
	if own, ok := strings.CutPrefix(path, module+"/"); ok {
		return own, true
	}
	host, _, _ := strings.Cut(path, "/")
	outside := strings.Contains(host, ".") || path == "net" || path == "net/http" || path == "database/sql"
	return path, outside
}

func moduleName(root string) (string, error) {
	lines, err := listLines(filepath.Join(root, "go.mod"))
	if err != nil {
		return "", err
	}
	for _, f := range lines {
		if len(f) == 2 && f[0] == "module" {
			return f[1], nil
		}
	}
	return "", fmt.Errorf("go.mod names no module")
}

// forbidden maps each import the table forbids to the first file that has it.
func forbidden(root string) (map[edge]string, error) {
	module, err := moduleName(root)
	if err != nil {
		return nil, err
	}
	files, err := sources(root)
	if err != nil {
		return nil, err
	}
	out := map[edge]string{}
	for _, s := range files {
		importer := filepath.ToSlash(filepath.Dir(s.path))
		for _, spec := range s.ast.Imports {
			path, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return nil, err
			}
			imported, checked := restricted(module, path)
			e := edge{importer, imported}
			if _, seen := out[e]; checked && !seen && !slices.Contains(allowed[importer], imported) {
				out[e] = s.path
			}
		}
	}
	return out, nil
}

func checkImports(root, listPath string) ([]string, error) {
	listed, err := readImportList(listPath)
	if err != nil {
		return nil, err
	}
	found, err := forbidden(root)
	if err != nil {
		return nil, err
	}
	var problems []string
	for e, file := range found {
		if _, ok := listed[e]; !ok {
			problems = append(problems, fmt.Sprintf("%s: %s may not import %s", file, e.importer, e.imported))
		}
	}
	for e, chunk := range listed {
		if _, ok := found[e]; !ok {
			problems = append(problems, fmt.Sprintf("%s: the exception \"%s %s\" (chunk %d) is gone; remove the line",
				filepath.Base(listPath), e.importer, e.imported, chunk))
		}
	}
	slices.Sort(problems)
	return problems, nil
}

// @test-link [[rule_atd_model_code_above_engine]]
func TestAllowedImports(t *testing.T) {
	problems, err := checkImports("../..", "../../"+importList)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range problems {
		t.Error(p)
	}
}

func TestImportGuardPlanted(t *testing.T) {
	cases := []struct {
		name     string
		importer string
		imported string
		list     string
		want     []string
	}{
		{name: "down", importer: "pkg/exploration", imported: "atd-tools/pkg/atom"},
		{name: "standard library", importer: "pkg/links", imported: "go/ast"},
		{name: "model code in a command", importer: "cmd/atd/cmd", imported: "atd-tools/pkg/ollama"},
		{name: "database in indexer", importer: "pkg/indexer", imported: "atd-tools/pkg/store"},
		{name: "up", importer: "pkg/exploration", imported: "atd-tools/pkg/coverage",
			want: []string{"pkg/exploration/x.go", "pkg/coverage", "may not import"}},
		{name: "model below", importer: "pkg/atom", imported: "atd-tools/pkg/ollama",
			want: []string{"pkg/atom/x.go", "pkg/ollama"}},
		{name: "links imports nothing of atd", importer: "pkg/links", imported: "atd-tools/config",
			want: []string{"config"}},
		{name: "rename over coverage", importer: "pkg/rename", imported: "atd-tools/pkg/coverage",
			want: []string{"pkg/rename/x.go"}},
		{name: "rename over indexer", importer: "pkg/rename", imported: "atd-tools/pkg/indexer",
			want: []string{"pkg/rename/x.go"}},
		{name: "rename over the graph", importer: "pkg/rename", imported: "atd-tools/pkg/exploration"},
		{name: "database outside indexer", importer: "cmd/atd/cmd", imported: "atd-tools/pkg/store",
			want: []string{"pkg/store"}},
		{name: "database driver below", importer: "pkg/exploration", imported: "database/sql",
			want: []string{"database/sql"}},
		{name: "network below", importer: "pkg/coverage", imported: "net/http",
			want: []string{"net/http"}},
		{name: "third party below", importer: "pkg/atom", imported: "google.golang.org/genai",
			want: []string{"google.golang.org/genai"}},
		{name: "package the table lacks", importer: "pkg/newcomer", imported: "atd-tools/config",
			want: []string{"pkg/newcomer/x.go"}},
		{name: "listed exception", importer: "pkg/atom", imported: "atd-tools/pkg/ollama",
			list: "pkg/atom pkg/ollama chunk 10"},
		{name: "listed exception that no longer exists", importer: "pkg/atom", imported: "fmt",
			list: "pkg/atom pkg/ollama chunk 10",
			want: []string{"pkg/atom pkg/ollama", "gone", "remove the line"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := plant(t, map[string]string{
				"go.mod":                  "module atd-tools\n",
				c.importer + "/x.go":      "package p\n\nimport _ \"" + c.imported + "\"\n",
				c.importer + "/x_test.go": "package p\n\nimport _ \"atd-tools/pkg/nowhere\"\n",
				"list.txt":                c.list + "\n",
			})
			problems, err := checkImports(dir, dir+"/list.txt")
			if err != nil {
				t.Fatal(err)
			}
			wantOne(t, problems, c.want)
		})
	}
}

func TestImportGuardRefusesABadList(t *testing.T) {
	for _, list := range []string{"pkg/atom pkg/ollama", "pkg/atom pkg/ollama chunk soon"} {
		dir := plant(t, map[string]string{"go.mod": "module atd-tools\n", "list.txt": list + "\n"})
		if _, err := checkImports(dir, dir+"/list.txt"); err == nil {
			t.Errorf("%q accepted", list)
		}
	}
}

func plant(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// wantOne expects no problem when want is empty, else one holding every part.
func wantOne(t *testing.T, problems, want []string) {
	t.Helper()
	if len(want) == 0 {
		if len(problems) != 0 {
			t.Errorf("unexpected problems: %q", problems)
		}
		return
	}
	if len(problems) != 1 {
		t.Fatalf("want one problem, got %q", problems)
	}
	for _, part := range want {
		if !strings.Contains(problems[0], part) {
			t.Errorf("%q lacks %q", problems[0], part)
		}
	}
}
