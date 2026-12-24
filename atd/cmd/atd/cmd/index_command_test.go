package cmd

// The commands that call a model run in this process, so that the fake
// provider stands in for it. They change the working directory and the
// loaded configuration, so their tests don't run in parallel.

import (
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"atd-tools/pkg/ollama"
	"atd-tools/pkg/store"
	"atd-tools/pkg/testutil"
	"atd-tools/pkg/testutil/fakeprovider"

	"github.com/spf13/pflag"
)

// fakeModels is the .atd of a project whose models are the fake provider's.
const fakeModels = `{"docs_path":"docs/","llm":{"providers":[{"name":"fake","base_url":"fake://ollama"}],` +
	`"models":{"fake-model":{"tasks":["code_analysis","text_analysis","text_generation"]},` +
	`"fake-embed":{"tasks":["embed"]}}}}`

// modelProject is the fixture project set up on the fake provider, made the
// working directory, with the home and cache directories moved aside. It
// returns the number of texts embedded so far.
func modelProject(t *testing.T) (*testutil.SB, *fakeprovider.Ollama, *atomic.Int32) {
	t.Helper()
	sb := testutil.Sandbox(t, "fixture_project")
	writeTestFile(t, sb.Root, ".atd", fakeModels)
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	t.Chdir(sb.Root)

	fake := fakeprovider.InstallOllama(t)
	fake.SetEmbedVector([]float32{1, 0, 0})
	embedded := &atomic.Int32{}
	embed := ollama.Embed
	ollama.Embed = func(baseURL, model, text string, timeoutMs int) ([]float32, error) {
		embedded.Add(1)
		return embed(baseURL, model, text, timeoutMs)
	}
	t.Cleanup(func() { ollama.Embed = embed })
	return sb, fake, embedded
}

// defaultFlags puts a command's flags back to their defaults: cobra keeps the
// values from one execution to the next, and other tests set some by hand.
func defaultFlags(args []string) {
	c, _, err := rootCmd.Find(args)
	if err != nil {
		return
	}
	c.Flags().VisitAll(func(f *pflag.Flag) {
		_ = f.Value.Set(f.DefValue)
		f.Changed = false
	})
}

// runInProcess executes one command line, of a command whose flags are all
// strings and booleans, in this process and returns what it printed.
func runInProcess(t *testing.T, args ...string) (string, error) {
	t.Helper()
	defaultFlags(args)
	read, write, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	printed := make(chan string, 1)
	go func() {
		b, _ := io.ReadAll(read)
		printed <- string(b)
	}()
	stdout := os.Stdout
	os.Stdout = write
	defer func() {
		os.Stdout = stdout
		rootCmd.SetArgs(nil)
		defaultFlags(args)
	}()

	rootCmd.SetArgs(args)
	runErr := rootCmd.Execute()
	write.Close()
	return <-printed, runErr
}

func indexOnce(t *testing.T) string {
	t.Helper()
	out, err := runInProcess(t, "index", "--mode", "all")
	if err != nil {
		t.Fatalf("index: %v\n%s", err, out)
	}
	return out
}

// @test-link [[service_atd_index]]
func TestIndexSkipsUnchangedFiles(t *testing.T) {
	sb, _, embedded := modelProject(t)

	out := indexOnce(t)
	wantLine(t, out, "across 14 files (0 skipped unchanged)")
	first := embedded.Load()
	if first == 0 {
		t.Fatal("nothing was embedded")
	}

	out = indexOnce(t)
	wantLine(t, out, "Indexed 0 chunks across 0 files (14 skipped unchanged)")
	if got := embedded.Load(); got != first {
		t.Errorf("unchanged files were embedded again: %d more", got-first)
	}

	later := time.Now().Add(time.Hour)
	if err := os.Chtimes(filepath.Join(sb.SrcDir, "beta.go"), later, later); err != nil {
		t.Fatal(err)
	}
	out = indexOnce(t)
	wantLine(t, out, "across 1 files (13 skipped unchanged)")
	if embedded.Load() == first {
		t.Error("the changed file was not embedded")
	}

	// The database is in the cache directory, not in the project.
	dbs, _ := filepath.Glob(filepath.Join(os.Getenv("XDG_CACHE_HOME"), "atd", "*"))
	if len(dbs) == 0 {
		t.Error("no index under the cache directory")
	}
	_ = filepath.WalkDir(sb.Root, func(path string, d fs.DirEntry, err error) error {
		if err == nil && strings.HasSuffix(path, ".db") {
			t.Errorf("an index was written in the project: %s", path)
		}
		return nil
	})
}

// @test-link [[service_atd_index]]
func TestIndexWithoutAnEmbeddingModelFails(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeTestFile(t, root, ".atd", `{"llm":{"providers":[{"name":"ide_agent","type":"passthrough"}]}}`)

	wantExit(t, atdCmd(t, root, "index"), 1, "embedding model")
}

// What the model of a flaky server does.
const (
	embeds int32 = iota
	embedsNothing
	failsOnePassage
	refusesLongTexts
)

// flakyProject is a project of two source files on a server that embeds as
// told, the home its index goes under, and the server's state.
func flakyProject(t *testing.T) (root, home string, state *atomic.Int32) {
	t.Helper()
	state = &atomic.Int32{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/tags" {
			fmt.Fprint(w, `{"models":[{"name":"zz-embed"}]}`)
			return
		}
		body, _ := io.ReadAll(r.Body)
		if now := state.Load(); now == embedsNothing || now == failsOnePassage && strings.Contains(string(body), "zzfail") {
			http.Error(w, "zz out of memory", http.StatusInternalServerError)
			return
		}
		if state.Load() == refusesLongTexts && len(body) > 400 {
			http.Error(w, `{"error":"the input length exceeds the context length"}`, http.StatusInternalServerError)
			return
		}
		fmt.Fprint(w, `{"embedding":[1,0,0]}`)
	}))
	t.Cleanup(server.Close)
	root, home = t.TempDir(), t.TempDir()
	writeTestFile(t, root, ".atd", `{"docs_path":"docs/","llm":{"providers":[{"name":"local","base_url":"`+server.URL+
		`","timeout_ms":5000}],"models":{"zz-embed":{"tasks":["embed"]}}}}`)
	writeTestFile(t, root, "src/whole.go", "package src\n\n// a passage long enough to be kept\n")
	var passages []string
	for _, name := range []string{"one", "two", "zzfail", "four", "five"} {
		passages = append(passages, "// a passage long enough to be kept: "+name)
	}
	writeTestFile(t, root, "src/split.go", strings.Join(passages, "\n\n")+"\n")
	return root, home, state
}

// storedRows reads the index under home: each row's file, date and passage.
func storedRows(t *testing.T, home string) []string {
	t.Helper()
	dbs, _ := filepath.Glob(filepath.Join(home, ".cache", "atd", "*", "index.db"))
	if len(dbs) != 1 {
		t.Fatalf("want one index, found %q", dbs)
	}
	st, err := store.NewStore(dbs[0])
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	entries, err := st.ListAll()
	if err != nil {
		t.Fatal(err)
	}
	var found []string
	for _, e := range entries {
		found = append(found, fmt.Sprintf("%s@%d %s", filepath.Base(e.AtomPath), e.Mtime, e.Content))
	}
	slices.Sort(found)
	return found
}

func rowsOf(rows []string, file string) (of []string) {
	for _, r := range rows {
		if strings.HasPrefix(r, file+"@") {
			of = append(of, r)
		}
	}
	return of
}

// @test-link [[service_atd_index]]
func TestIndexWithNoEmbeddingFailsAndWritesNothing(t *testing.T) {
	t.Parallel()
	root, home, state := flakyProject(t)
	index := func() cliResult { return atdHome(t, root, home, "", "index") }
	before := filesUnder(t, root, home)
	state.Store(embedsNothing)

	wantExit(t, index(), 1, "zz-embed", "zz out of memory")
	if after := filesUnder(t, root, home); !slices.Equal(before, after) {
		t.Errorf("files changed:\nbefore %q\nafter  %q", before, after)
	}

	state.Store(embeds)
	wantExit(t, index(), 0)
	stored := storedRows(t, home)
	later := time.Now().Add(time.Hour)
	if err := os.Chtimes(filepath.Join(root, "src/whole.go"), later, later); err != nil {
		t.Fatal(err)
	}
	state.Store(embedsNothing)

	wantExit(t, index(), 1, "zz-embed")
	if after := storedRows(t, home); !slices.Equal(stored, after) {
		t.Errorf("the index changed:\nbefore %q\nafter  %q", stored, after)
	}
}

// @test-link [[service_atd_index]]
func TestIndexNamesTheFilesItLeftAndASecondRunFinishes(t *testing.T) {
	t.Parallel()
	root, home, state := flakyProject(t)
	index := func() cliResult { return atdHome(t, root, home, "", "index") }
	state.Store(failsOnePassage)

	r := index()
	wantExit(t, r, 1, "src/split.go", "zz-embed", "zz out of memory")
	wantLine(t, r.Out, "Indexed 1 chunks across 1 files (0 skipped unchanged)")
	if strings.Contains(r.All(), "Usage:") || strings.Contains(r.Err, "src/whole.go") {
		t.Errorf("only the file left is named:\n%s", r.All())
	}
	rows := storedRows(t, home)
	if len(rowsOf(rows, "whole.go")) != 1 || len(rows) != 1 {
		t.Errorf("want the complete file alone, got %q", rows)
	}

	state.Store(embeds)
	r = index()
	wantExit(t, r, 0)
	wantLine(t, r.Out, "Indexed 5 chunks across 1 files (1 skipped unchanged)")
	if rows := storedRows(t, home); len(rowsOf(rows, "split.go")) != 5 {
		t.Errorf("split.go is not complete: %q", rows)
	}
}

// @test-link [[mechanic_index_chunking]]
func TestIndexCutsWhatTheServerRefusesForItsLength(t *testing.T) {
	t.Parallel()
	root, home, state := flakyProject(t)
	writeTestFile(t, root, "src/long.go", "package src\n\n"+strings.Repeat("// a line of a dense table\n", 40))
	state.Store(refusesLongTexts)

	r := atdHome(t, root, home, "", "index")

	wantExit(t, r, 0)
	if got := len(rowsOf(storedRows(t, home), "long.go")); got < 2 {
		t.Errorf("long.go is stored in %d rows", got)
	}
}
