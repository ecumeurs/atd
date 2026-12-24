package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"atd-tools/pkg/links"
	"atd-tools/pkg/testutil"
)

// wantLine checks that one line of the output holds all the texts.
func wantLine(t *testing.T, out string, texts ...string) {
	t.Helper()
	for _, line := range strings.Split(out, "\n") {
		if !slices.ContainsFunc(texts, func(s string) bool { return !strings.Contains(line, s) }) {
			return
		}
	}
	t.Errorf("no line holds all of %q:\n%s", texts, out)
}

func decodeJSON(t *testing.T, out string, v any) {
	t.Helper()
	if err := json.Unmarshal([]byte(out), v); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
}

// @test-link [[service_atd_links]]
func TestLinksListingForms(t *testing.T) {
	t.Parallel()
	sb := testutil.Sandbox(t, "fixture_project")
	writeTestFile(t, sb.Root, "src/extra.go", "package src\n\nfunc Bare() {}\n")

	t.Run("summary", func(t *testing.T) {
		out := atdOK(t, sb.Root, "links")
		wantLine(t, out, "6 tags in 5 files")
		wantLine(t, out, "6", "on a declaration")
		wantLine(t, out, "No link problems.")
	})

	t.Run("file", func(t *testing.T) {
		out := atdOK(t, sb.Root, "links", "src/beta.go")
		wantLine(t, out, "4-6", "Beta", "@spec-link [[api_zzfix_beta]]")
		wantLine(t, out, "14-16", "BetaHelper", "@spec-link [[api_zzfix_beta]]")
		if strings.Contains(out, "gamma") {
			t.Errorf("a file listing shows another file:\n%s", out)
		}
	})

	t.Run("directory", func(t *testing.T) {
		out := atdOK(t, sb.Root, "links", "src")
		wantLine(t, out, "src/beta_test.go", "test")
		wantLine(t, out, "TestGamma", "@test-link [[mech_zzfix_gamma]]")
		wantLine(t, out, "Untested", "@spec-link [[rule_zzfix_untested]]")
	})

	t.Run("untagged", func(t *testing.T) {
		out := atdOK(t, sb.Root, "links", "--untagged", "src/extra.go", "src/beta.go")
		wantLine(t, out, "Bare")
		if strings.Contains(out, "BetaHelper") {
			t.Errorf("--untagged lists a tagged declaration:\n%s", out)
		}
	})

	t.Run("atom", func(t *testing.T) {
		out := atdOK(t, sb.Root, "links", "--atom", "api_zzfix_beta")
		wantLine(t, out, "[[api_zzfix_beta]]", "3 tags")
		wantLine(t, out, "spec", "src/beta.go:3", "Beta")
		wantLine(t, out, "spec", "src/beta.go:13", "BetaHelper")
		wantLine(t, out, "test", "src/beta_test.go:5", "TestBeta")
		wantLine(t, atdOK(t, sb.Root, "links", "--atom", "vision_zzfix"), "not linked")
		wantExit(t, atdCmd(t, sb.Root, "links", "--atom", "api_zzfix_nope"), 1, "api_zzfix_nope")
	})

	t.Run("atom_json", func(t *testing.T) {
		var tags []links.Tag
		decodeJSON(t, atdOK(t, sb.Root, "links", "--atom", "api_zzfix_beta", "--json"), &tags)
		if len(tags) != 3 || tags[0].File != "src/beta.go" || tags[0].Line != 3 || tags[0].DeclName != "Beta" {
			t.Errorf("tags = %+v", tags)
		}
	})

	t.Run("file_json", func(t *testing.T) {
		var scans []links.FileScan
		decodeJSON(t, atdOK(t, sb.Root, "links", "--json", "src/beta.go"), &scans)
		if len(scans) != 1 || scans[0].File != "src/beta.go" || len(scans[0].Tags) != 2 || len(scans[0].Decls) < 2 {
			t.Errorf("scans = %+v", scans)
		}
	})
}

// @test-link [[service_atd_links]]
func TestLinksProblemListing(t *testing.T) {
	t.Parallel()
	sb := testutil.Sandbox(t, "fixture_project")
	writeTestFile(t, sb.Root, "src/loose.go", fileWideTag)
	writeTestFile(t, sb.Root, "src/wrong.go", "package src\n\n// @spec-link [[api_zzfix_nope]]\nfunc Nope() {}\n\n"+
		"// @spec-link [[req_zzfix_alpha]]\nfunc Required() {}\n")

	r := atdCmd(t, sb.Root, "links", "--problems")
	wantExit(t, r, 2)
	for _, code := range []string{"unknown-atom", "file-wide", "type-not-linkable"} {
		wantLine(t, r.Out, code)
	}
	wantLine(t, r.Out, "src/wrong.go", "api_zzfix_nope")
	wantLine(t, r.Out, "src/wrong.go", "req_zzfix_alpha")
	wantLine(t, r.Out, "src/loose.go", "api_zzfix_beta")

	// Limited to the paths given.
	one := atdCmd(t, sb.Root, "links", "--problems", "src/loose.go")
	wantExit(t, one, 2, "src/loose.go")
	if strings.Contains(one.Out, "src/wrong.go") {
		t.Errorf("--problems on one file lists another:\n%s", one.Out)
	}

	var list []struct {
		Code string    `json:"code"`
		Tag  links.Tag `json:"tag"`
	}
	asJSON := atdCmd(t, sb.Root, "links", "--problems", "--json")
	wantExit(t, asJSON, 2)
	decodeJSON(t, asJSON.Out, &list)
	var got []string
	for _, p := range list {
		got = append(got, p.Code+" "+p.Tag.File+" "+p.Tag.ID)
	}
	slices.Sort(got)
	want := []string{
		"file-wide src/loose.go api_zzfix_beta",
		"type-not-linkable src/wrong.go req_zzfix_alpha",
		"unknown-atom src/wrong.go api_zzfix_nope",
	}
	if !slices.Equal(got, want) {
		t.Errorf("--problems --json = %q, want %q", got, want)
	}

	summary := atdOK(t, sb.Root, "links")
	wantLine(t, summary, "1", "file-wide")
	wantLine(t, summary, "1", "unknown-atom")
}

// @test-link [[service_atd_search]]
// @test-link [[mechanic_search_grep]]
func TestSearchGrep(t *testing.T) {
	t.Parallel()
	sb := testutil.Sandbox(t, "fixture_project")
	const word = "Quokka"
	writeTestFile(t, sb.Root, "src/found.go", "package src\n\n// "+word+"\n// "+word+" again\n")
	writeTestFile(t, sb.Root, "src/lower.go", "package src\n\n// quokka\n")
	writeTestFile(t, sb.Root, "notes.txt", word)
	writeTestFile(t, sb.Root, ".git/hidden.go", word)
	writeTestFile(t, sb.Root, ".atd.d/hidden.go", word)
	writeTestFile(t, sb.Root, "docs/live.atom.md", "---\nid: live\nstatus: DRAFT\n---\n"+word+"\n")
	writeTestFile(t, sb.Root, "docs/retired.atom.md", "---\nid: retired\nstatus: DEPRECATED\n---\n"+word+"\n")

	out := atdOK(t, sb.Root, "search", "--grep", word)
	wantLine(t, out, "Found match in", "src/found.go")
	wantLine(t, out, "Found match in", "docs/live.atom.md")
	wantLine(t, out, "Found 2 matches for '"+word+"'")

	got := strings.Fields(atdOK(t, sb.Root, "search", "--grep", word, "-P"))
	slices.Sort(got)
	want := []string{filepath.Join(sb.Root, "docs/live.atom.md"), filepath.Join(sb.Root, "src/found.go")}
	if !slices.Equal(got, want) {
		t.Errorf("search -P = %q, want %q", got, want)
	}

	wantExit(t, atdCmd(t, sb.Root, "search"), 1, "--grep")
}

// @test-link [[specification_atd_config]]
func TestConfigList(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeTestFile(t, root, ".atd", `{"docs_path":"specs/","code_paths":["lib/"],"max_depth":3}`)
	writeTestFile(t, root, "sub/.keep", "")

	var cfg struct {
		DocsPath   string          `json:"docs_path"`
		CodePaths  []string        `json:"code_paths"`
		MaxDepth   int             `json:"max_depth"`
		Extensions map[string]bool `json:"supported_extensions"`
	}
	// From a subdirectory: the file found above is the one in force.
	decodeJSON(t, atdOK(t, filepath.Join(root, "sub"), "config", "list"), &cfg)
	if cfg.DocsPath != "specs/" || !slices.Equal(cfg.CodePaths, []string{"lib/"}) || cfg.MaxDepth != 3 {
		t.Errorf("config in force = %+v", cfg)
	}
	if !cfg.Extensions[".go"] {
		t.Error("the defaults are not listed beside what .atd sets")
	}
}

// @test-link [[service_atd_query]]
func TestQueryPathsOnly(t *testing.T) {
	t.Parallel()
	sb := testutil.Sandbox(t, "fixture_project")

	var got []string
	decodeJSON(t, atdOK(t, sb.Root, "query", "-f", "id", "-s", "api_zzfix_beta", "-P"), &got)
	want := []string{filepath.Join(sb.DocsDir, "api_zzfix_beta.atom.md")}
	if !slices.Equal(got, want) {
		t.Errorf("query -P = %q, want %q", got, want)
	}
}

// @test-link [[mechanic_atd_weave]]
func TestWeaveFillsDependents(t *testing.T) {
	t.Parallel()
	sb := testutil.Sandbox(t, "fixture_project")
	writeTestFile(t, sb.Root, "docs/rule_zzfix_parent.atom.md",
		"---\nid: rule_zzfix_parent\ntype: RULE\nstatus: DRAFT\nparents: []\ndependents: []\n---\n")
	writeTestFile(t, sb.Root, "docs/rule_zzfix_child.atom.md",
		"---\nid: rule_zzfix_child\ntype: RULE\nstatus: DRAFT\nparents:\n  - [[rule_zzfix_parent]]\ndependents: []\n---\n")

	atdOK(t, sb.Root, "weave")

	parent, err := os.ReadFile(filepath.Join(sb.DocsDir, "rule_zzfix_parent.atom.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(parent), "[[rule_zzfix_child]]") {
		t.Errorf("weave did not add the child to the parent's dependents:\n%s", parent)
	}
}

func TestConfigModelReportsEveryTask(t *testing.T) {
	t.Parallel()
	sb := testutil.Sandbox(t, "fixture_project")

	// The fixture configures no provider, so nothing is contacted.
	out := atdOK(t, sb.Root, "config", "model")
	for _, task := range []string{"code_analysis", "text_analysis", "embed"} {
		wantLine(t, out, task, "->")
	}
	// No command asks for this one; a configuration may still name it.
	if strings.Contains(out, "text_generation") {
		t.Errorf("config model lists a task nothing uses:\n%s", out)
	}
}

// A tag without brackets whose word names no atom is prose about the syntax.
//
// @test-link [[specification_atd_link_placement]]
// @test-link [[service_atd_links]]
func TestLinksLeavesProseOut(t *testing.T) {
	t.Parallel()
	sb := testutil.Sandbox(t, "fixture_project")
	writeTestFile(t, sb.Root, "src/prose.go", "package src\n\n"+
		"// no matching @test-link anywhere\nfunc Prose() {}\n\n"+
		"// @spec-link api_zzfix_beta\nfunc Old() {}\n")
	writeTestFile(t, sb.Root, "src/only.go", "package src\n\n// no matching @test-link anywhere\nfunc Only() {}\n")

	summary := atdOK(t, sb.Root, "links")
	wantLine(t, summary, "7 tags in 6 files")
	wantLine(t, summary, "No link problems.")

	out := atdOK(t, sb.Root, "links", "src/prose.go", "src/only.go")
	wantLine(t, out, "Old", "@spec-link [[api_zzfix_beta]]")
	if strings.Contains(out, "anywhere") {
		t.Errorf("a file listing holds prose:\n%s", out)
	}
	untagged := atdOK(t, sb.Root, "links", "--untagged", "src/prose.go")
	wantLine(t, untagged, "Prose")

	var scans []links.FileScan
	decodeJSON(t, atdOK(t, sb.Root, "links", "--json", "src/prose.go", "src/only.go"), &scans)
	var ids []string
	for _, s := range scans {
		for _, tag := range s.Tags {
			ids = append(ids, tag.ID)
		}
	}
	if !slices.Equal(ids, []string{"api_zzfix_beta"}) {
		t.Errorf("--json tags = %q", ids)
	}
	if dir := atdOK(t, sb.Root, "links", "src"); strings.Contains(dir, "anywhere") || strings.Contains(dir, "src/only.go") {
		t.Errorf("a directory listing holds prose:\n%s", dir)
	}
}

// @test-link [[service_atd_query]]
func TestQueryRefusesAnUnknownField(t *testing.T) {
	t.Parallel()
	sb := testutil.Sandbox(t, "fixture_project")

	r := atdCmd(t, sb.Root, "query", "-f", "parents", "-s", "req_zzfix")
	wantExit(t, r, 1, `"parents"`, "id, name", "status, layer, type, tags")
	if r.Out != "" {
		t.Errorf("a refused query printed on stdout:\n%s", r.Out)
	}
	for _, field := range []string{"id", "ID", "name", "human_name", "status", "layer", "type", "tags", ""} {
		wantExit(t, atdCmd(t, sb.Root, "query", "-f", field, "-s", "zzfix"), 0)
	}
}
