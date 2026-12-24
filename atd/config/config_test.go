package config

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func writeConfig(t *testing.T, dir, body string) string {
	t.Helper()
	path := filepath.Join(dir, FileName)
	if err := os.WriteFile(path, []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

// @test-link [[specification_atd_config]]
func TestReadNamesAFileThatIsNotJSON(t *testing.T) {
	for _, body := range []string{`{"docs_path": "docs/",}`, ``, `["docs/"]`} {
		path := writeConfig(t, t.TempDir(), body)
		if _, err := Read(path); err == nil || !strings.Contains(err.Error(), path) || !strings.Contains(err.Error(), "init --force") {
			t.Errorf("%q: %v", body, err)
		}
	}
}

func TestReadPassesOverAKeyOfTheWrongType(t *testing.T) {
	cfg, err := Read(writeConfig(t, t.TempDir(), `{"SupportedExtensions": [".zz"], "docs_path": "specs", "max_depth": 3}`))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DocsPath != "specs" || cfg.MaxDepth != 3 || !reflect.DeepEqual(cfg.SupportedExtensions, Default().SupportedExtensions) {
		t.Errorf("got %+v", cfg)
	}
}

// A file's keys must not reach the defaults the next one is read over.
//
// @test-link [[rule_atd_project_own_settings]]
func TestReadLeavesTheDefaultsAlone(t *testing.T) {
	want := Default()
	if _, err := Read(writeConfig(t, t.TempDir(), `{"supported_extensions": {".zz": true}, "orphan_excluded_types": {"RULE": true}}`)); err != nil {
		t.Fatal(err)
	}
	if got := Default(); !reflect.DeepEqual(got, want) {
		t.Errorf("the defaults became %+v", got)
	}
}

func TestLoadFromDirLooksInNoOtherDirectory(t *testing.T) {
	saved := Snapshot()
	defer Restore(saved)
	root := t.TempDir()
	writeConfig(t, root, `{"docs_path": "specs"}`)
	below := filepath.Join(root, "below")
	if err := os.Mkdir(below, 0755); err != nil {
		t.Fatal(err)
	}

	if err := LoadFromDir(below); err != nil {
		t.Fatal(err)
	}
	if ProjectRoot() != below || DocsDir() != filepath.Join(below, "docs") || !LoadedFromFallback() {
		t.Errorf("root %s, docs %s, fallback %v", ProjectRoot(), DocsDir(), LoadedFromFallback())
	}
	if err := LoadFromDir(root); err != nil {
		t.Fatal(err)
	}
	if ProjectRoot() != root || DocsDir() != filepath.Join(root, "specs") || LoadedFromFallback() {
		t.Errorf("root %s, docs %s, fallback %v", ProjectRoot(), DocsDir(), LoadedFromFallback())
	}
}

// @test-link [[service_atd_tiered_provider]]
func TestOnlyAModelGivenTheTaskMakesEmbeddings(t *testing.T) {
	c := Config{Model: "old", LLM: LLMConfig{FallbackModel: "last", Models: map[string]ModelConfig{
		"any": {Tasks: []string{"*"}, Priority: 9},
	}}}
	if got := c.ModelsFor(EmbedTask); len(got) != 0 {
		t.Errorf("embed is served by %v", got)
	}
	if got := c.ModelsFor("code_analysis"); !slices.Equal(got, []string{"any"}) {
		t.Errorf("code_analysis is served by %v", got)
	}
	c.LLM.Models["vectors"] = ModelConfig{Tasks: []string{"embed"}}
	if got := c.ModelsFor(EmbedTask); !slices.Equal(got, []string{"vectors"}) {
		t.Errorf("embed is served by %v", got)
	}
	c.LLM.Models = nil
	if got := c.ModelsFor("code_analysis"); !slices.Equal(got, []string{"last"}) {
		t.Errorf("without a model, code_analysis is served by %v", got)
	}
}
