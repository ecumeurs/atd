package cmd

// The commands that use a model, when none answers.

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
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
