package cmd

// The commands that call a model run in this process, so that the fake
// provider stands in for it. They change the working directory and the
// loaded configuration, so their tests don't run in parallel.

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"atd-tools/pkg/ollama"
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
