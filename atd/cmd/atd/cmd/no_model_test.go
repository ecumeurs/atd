package cmd

// The commands that use a model, when none answers.

import (
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"atd-tools/pkg/ollama"
	"atd-tools/pkg/testutil"
)

// unreachable names models on a server nothing listens on, followed by the
// passthrough entry `init` writes.
const unreachable = `{"docs_path":"docs/","llm":{"providers":[` +
	`{"name":"local","base_url":"http://127.0.0.1:1","timeout_ms":500},{"name":"ide_agent","type":"passthrough"}],` +
	`"models":{"zz-generate":{"tasks":["code_analysis","text_analysis"]},"zz-embed":{"tasks":["embed"]}}}}`

// filesUnder lists every file and directory below the roots.
func filesUnder(t *testing.T, roots ...string) []string {
	t.Helper()
	var found []string
	for _, root := range roots {
		err := filepath.WalkDir(root, func(path string, _ fs.DirEntry, err error) error {
			found = append(found, path)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return found
}

// @test-link [[rule_atd_core_needs_no_model]]
func TestModelCommandsWithoutAModelFailAndWriteNothing(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		args  []string
		model string
	}{
		{"map", []string{"map", "--file", "src/beta.go"}, "zz-generate"},
		{"map --atom", []string{"map", "--file", "src/beta.go", "--atom", "api_zzfix_beta"}, "zz-generate"},
		{"map --new", []string{"map", "--file", "src/beta.go", "--new"}, "zz-generate"},
		{"index", []string{"index", "--mode", "all"}, "zz-embed"},
		{"search --query", []string{"search", "--query", "beta"}, "zz-embed"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			sb := testutil.Sandbox(t, "fixture_project")
			writeTestFile(t, sb.Root, ".atd", unreachable)
			home := t.TempDir()
			before := filesUnder(t, sb.Root, home)

			r := atdHome(t, sb.Root, home, "", c.args...)

			wantExit(t, r, 1, c.model)
			if after := filesUnder(t, sb.Root, home); !slices.Equal(before, after) {
				t.Errorf("files changed:\nbefore %q\nafter  %q", before, after)
			}
			if strings.Contains(r.All(), "Usage:") {
				t.Errorf("the failure is buried under the usage text:\n%s", r.All())
			}
		})
	}
}

// Discover needs both kinds of model: a server with only the generating one
// must not pass for a search that found nothing.
func TestMapDiscoverWithoutAnEmbeddingModelFails(t *testing.T) {
	sb, fake, _ := modelProject(t)
	// A server of its own: the list of a server's models is cached.
	writeTestFile(t, sb.Root, ".atd", strings.Replace(fakeModels, "fake://ollama", "fake://generate-only", 1))
	fake.SetJSON(`{"intent": "x", "recommendations": []}`)
	ollama.ListModels = func(string, int) ([]string, error) { return []string{"fake-model"}, nil }
	before := filesUnder(t, sb.Root, os.Getenv("HOME"))

	out, err := runInProcess(t, "map", "--file", "src/beta.go")

	if err == nil || !strings.Contains(err.Error(), "fake-embed") {
		t.Errorf("want a failure naming fake-embed, got %v\n%s", err, out)
	}
	if after := filesUnder(t, sb.Root, os.Getenv("HOME")); !slices.Equal(before, after) {
		t.Errorf("files changed:\nbefore %q\nafter  %q", before, after)
	}
}

// embeddingServer lists an embedding model and, once told to, fails to embed.
func embeddingServer(t *testing.T) (url string, fail *atomic.Bool) {
	t.Helper()
	fail = &atomic.Bool{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/tags":
			fmt.Fprint(w, `{"models":[{"name":"zz-embed"}]}`)
		case r.URL.Path == "/api/embeddings" && !fail.Load():
			fmt.Fprint(w, `{"embedding":[1,0,0]}`)
		default:
			http.Error(w, "zz out of memory", http.StatusInternalServerError)
		}
	}))
	t.Cleanup(server.Close)
	return server.URL, fail
}

// When only the embedding of the query fails, the project is searched for the
// text itself.
//
// @test-link [[service_atd_search]]
func TestSearchQueryFallsBackToALiteralSearch(t *testing.T) {
	t.Parallel()
	const word = "Quokka"
	url, fail := embeddingServer(t)
	sb := testutil.Sandbox(t, "fixture_project")
	writeTestFile(t, sb.Root, ".atd", `{"docs_path":"docs/","llm":{"providers":[{"name":"local","base_url":"`+url+
		`","timeout_ms":5000}],"models":{"zz-embed":{"tasks":["embed"]}}}}`)
	writeTestFile(t, sb.Root, "src/found.go", "package src\n\n// "+word+"\n")
	writeTestFile(t, sb.Root, "src/other.go", "package src\n\n// "+word+"\n")
	writeTestFile(t, sb.Root, "docs/rule_zzfix_quokka.atom.md", "---\nid: rule_zzfix_quokka\nstatus: DRAFT\n---\n"+word+"\n")
	home := t.TempDir()
	search := func(args ...string) cliResult {
		return atdHome(t, sb.Root, home, "", append([]string{"search", "--query"}, args...)...)
	}
	paths := func(r cliResult) []string {
		got := strings.Fields(r.Out)
		slices.Sort(got)
		return got
	}
	abs := func(rels ...string) []string {
		var out []string
		for _, rel := range rels {
			out = append(out, filepath.Join(sb.Root, rel))
		}
		return out
	}

	// Without an index nothing is searched, whether the server embeds or not.
	for _, failing := range []bool{false, true} {
		fail.Store(failing)
		r := search(word)
		wantExit(t, r, 1, "atd index")
		if r.Out != "" {
			t.Errorf("failing=%v: a search without an index printed:\n%s", failing, r.Out)
		}
	}
	fail.Store(false)
	wantExit(t, atdHome(t, sb.Root, home, "", "index", "--mode", "all"), 0)
	fail.Store(true)

	r := search(word)
	wantExit(t, r, 0, "src/found.go", "src/other.go", "docs/rule_zzfix_quokka.atom.md", "Found 3 matches")
	if !strings.Contains(r.Err, "falling back to keyword search") || !strings.Contains(r.Err, "zz out of memory") {
		t.Errorf("no notice on stderr:\n%s", r.Err)
	}
	for _, wrong := range []string{"Semantic", "Similarity", "falling back"} {
		if strings.Contains(r.Out, wrong) {
			t.Errorf("stdout of the literal search says %q:\n%s", wrong, r.Out)
		}
	}

	r = search("zz_no_such_text")
	wantExit(t, r, 0, "Found 0 matches", "falling back to keyword search")

	r = search(word, "-P")
	wantExit(t, r, 0)
	if got, want := paths(r), abs("docs/rule_zzfix_quokka.atom.md", "src/found.go", "src/other.go"); !slices.Equal(got, want) {
		t.Errorf("-P = %q, want %q", got, want)
	}
	if got, want := paths(search(word, "-P", "--scope", "code")), abs("src/found.go", "src/other.go"); !slices.Equal(got, want) {
		t.Errorf("--scope code = %q, want %q", got, want)
	}
	if got, want := paths(search(word, "-P", "--scope", "docs")), abs("docs/rule_zzfix_quokka.atom.md"); !slices.Equal(got, want) {
		t.Errorf("--scope docs = %q, want %q", got, want)
	}
	if got := paths(search(word, "-P", "--limit", "2")); len(got) != 2 {
		t.Errorf("--limit 2 = %q", got)
	}
	// The limit counts what the scope admits.
	if got, want := paths(search(word, "-P", "--scope", "code", "--limit", "2")), abs("src/found.go", "src/other.go"); !slices.Equal(got, want) {
		t.Errorf("--scope code --limit 2 = %q, want %q", got, want)
	}
}

// @test-link [[service_atd_search]]
func TestSearchRefusesANegativeLimit(t *testing.T) {
	t.Parallel()
	sb := testutil.Sandbox(t, "fixture_project")
	writeTestFile(t, sb.Root, ".atd", unreachable)
	r := atdCmd(t, sb.Root, "search", "--query", "x", "--limit", "-1")
	wantExit(t, r, 1, "--limit")
	if strings.Contains(r.All(), "zz-embed") || strings.Contains(r.All(), "server") {
		t.Errorf("a model was looked for first:\n%s", r.All())
	}
}

// generalServer has general models only, and counts the requests it gets.
func generalServer(t *testing.T) (url string, requests *atomic.Int32) {
	t.Helper()
	requests = &atomic.Int32{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		switch r.URL.Path {
		case "/api/tags":
			fmt.Fprint(w, `{"models":[{"name":"zz-general"},{"name":"zz-last"}]}`)
		case "/api/embeddings":
			fmt.Fprint(w, `{"embedding":[1,0,0]}`)
		default:
			fmt.Fprint(w, `{"response":"{\"intent\": \"zz intent\", \"Confidence\": 71, \"Mismatches\": []}","done":true}`)
		}
	}))
	t.Cleanup(server.Close)
	return server.URL, requests
}

// @test-link [[service_atd_tiered_provider]]
// @test-link [[service_atd_index]]
func TestNoGeneralModelStandsInForTheEmbeddingOne(t *testing.T) {
	t.Parallel()
	url, requests := generalServer(t)
	sb := testutil.Sandbox(t, "fixture_project")
	writeTestFile(t, sb.Root, ".atd", `{"docs_path":"docs/","llm":{"providers":[{"name":"local","base_url":"`+url+
		`","timeout_ms":5000}],"models":{"zz-general":{"tasks":["*"]}},"fallback_model":"zz-last"}}`)
	home := t.TempDir()
	before := filesUnder(t, sb.Root, home)

	for _, args := range [][]string{{"index"}, {"index", "--mode", "all"}, {"search", "--query", "beta"}, {"map", "--file", "src/beta.go"}} {
		r := atdHome(t, sb.Root, home, "", args...)
		wantExit(t, r, 1, "task embed", "llm.models")
		if r.Out != "" {
			t.Errorf("atd %v printed:\n%s", args, r.Out)
		}
	}
	if n := requests.Load(); n != 0 {
		t.Errorf("%d requests were made for a task no model has", n)
	}

	wantExit(t, atdHome(t, sb.Root, home, "", "map", "--file", "src/beta.go", "--atom", "api_zzfix_beta"), 0, "71")
	wantExit(t, atdHome(t, sb.Root, home, "", "map", "--file", "src/beta.go", "--new"), 0, "zz intent")
	model := atdHome(t, sb.Root, home, "", "config", "model")
	wantExit(t, model, 0)
	wantLine(t, model.Out, "embed", "Missing")
	wantLine(t, model.Out, "code_analysis", "zz-general", "Ready")
	wantExit(t, atdHome(t, sb.Root, home, "", "stats"), 0, "total_atoms")
	wantExit(t, atdHome(t, sb.Root, home, "", "lint"), 0)
	if after := filesUnder(t, sb.Root, home); !slices.Equal(before, after) {
		t.Errorf("files changed:\nbefore %q\nafter  %q", before, after)
	}
}

// @test-link [[service_atd_map]]
func TestMapSaysOnStderrThatAProjectHasNoIndex(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/tags":
			fmt.Fprint(w, `{"models":[{"name":"zz-general"},{"name":"zz-embed"}]}`)
		case "/api/embeddings":
			fmt.Fprint(w, `{"embedding":[1,0,0]}`)
		default:
			fmt.Fprint(w, `{"response":"{\"intent\": \"zz intent\", \"recommendations\": []}","done":true}`)
		}
	}))
	t.Cleanup(server.Close)
	sb := testutil.Sandbox(t, "fixture_workspace")
	writeTestFile(t, sb.Root, "zzfix_a/.atd", `{"docs_path":"docs/","llm":{"providers":[{"name":"local","base_url":"`+server.URL+
		`","timeout_ms":5000}],"models":{"zz-general":{"tasks":["*"]},"zz-embed":{"tasks":["embed"]}}}}`)

	r := atdCmd(t, sb.Sub("zzfix_a").Root, "map", "--file", "src/alpha.go")

	wantExit(t, r, 0)
	for _, name := range []string{`"zzfix_a"`, `"zzfix_b"`} {
		wantLine(t, r.Err, "Notice: semantic search unavailable for project "+name)
	}
	if strings.Contains(r.Out, "Notice") {
		t.Errorf("the notice is in the answer:\n%s", r.Out)
	}
}
