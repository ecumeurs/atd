package cmd

// What every command makes of a project: its settings, its atoms, its files.

import (
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"atd-tools/pkg/testutil"
)

// @test-link [[specification_atd_config]]
func TestABrokenConfigurationStopsEveryCommand(t *testing.T) {
	t.Parallel()
	sb := testutil.Sandbox(t, "fixture_project")
	writeTestFile(t, sb.Root, ".atd", `{"docs_path": "docs/",}`)
	file := filepath.Join(sb.Root, ".atd")
	before := filesUnder(t, sb.Root)

	for _, args := range [][]string{
		{"check", "--full"}, {"stats"}, {"lint"}, {"links"}, {"query", "-s", "a"}, {"crawl"}, {"trace", "api_zzfix_beta"},
		{"weave"}, {"update", "-f", "docs/api_zzfix_beta.atom.md", "--set", "priority=1"}, {"search", "--grep", "x"},
		{"search", "--query", "x"}, {"index"}, {"map", "--file", "src/beta.go"}, {"config", "list"}, {"config", "model"},
		{"workspace", "list"}, {"init"}, {"init", "--upgrade"}, {"init", "--upgrade", "--force"},
	} {
		r := atdCmd(t, sb.SrcDir, args...)
		wantExit(t, r, 1, file, "init --force")
		if r.Out != "" || strings.Contains(r.Err, "Usage:") || strings.Count(r.Err, file) != 1 {
			t.Errorf("atd %v:\nstdout %s\nstderr %s", args, r.Out, r.Err)
		}
	}
	for _, args := range [][]string{{"config"}, {"workspace"}, {"help"}, {"help", "stats"}, {"stats", "--help"}, {"--help"}, {}} {
		wantExit(t, atdCmd(t, sb.SrcDir, args...), 0, "Usage:")
	}
	if after := filesUnder(t, sb.Root); !slices.Equal(before, after) {
		t.Errorf("files changed:\nbefore %q\nafter  %q", before, after)
	}

	wantExit(t, atdCmd(t, sb.Root, "init", "--force"), 0, file)
	wantExit(t, atdCmd(t, sb.SrcDir, "config", "list"), 0, "docs/")
}

// @test-link [[specification_atd_config]]
func TestInitUpgradeElsewhereNamesABrokenConfiguration(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeTestFile(t, root, ".atd", `{`)
	wantExit(t, atdCmd(t, t.TempDir(), "init", "--upgrade", "--dir", root), 1, filepath.Join(root, ".atd"))
	if got := readTestFile(t, filepath.Join(root, ".atd")); got != `{` {
		t.Errorf("the file was rewritten: %s", got)
	}
}

// A fixture outside the docs path stands in for nothing, an atom deep below it
// counts, and every command counts the same ones.
//
// @test-link [[rule_atd_atoms_are_those_under_docs_path]]
// @test-link [[service_atd_lint]]
func TestEveryCommandCountsTheSameAtoms(t *testing.T) {
	t.Parallel()
	sb := testutil.Sandbox(t, "fixture_project")
	atom := func(id, status string) string {
		return "---\nid: " + id + "\nhuman_name: \"zz\"\ntype: RULE\nlayer: ARCHITECTURE\nversion: 1.0\nstatus: " + status +
			"\npriority: 3\ntags: []\nparents: []\ndependents: []\n---\n\n## INTENT\na\n\n## THE RULE / LOGIC\nb\n"
	}
	writeTestFile(t, sb.Root, "docs/deep/er/rule_zzfix_deep.atom.md", atom("rule_zzfix_deep", "DEPRECATED"))
	writeTestFile(t, sb.Root, "fixtures/docs/api_zzfix_beta.atom.md", atom("api_zzfix_beta", "DEPRECATED"))
	writeTestFile(t, sb.Root, "fixtures/docs/rule_zzfix_stray.atom.md", atom("rule_zzfix_stray", "STABLE"))
	writeTestFile(t, sb.Root, "src/stray.go", "package src\n\n// @spec-link [[rule_zzfix_stray]]\nfunc Stray() {}\n")
	const want = 10 // the nine of the fixture and the deep one

	var stats struct {
		Total      int `json:"total_atoms"`
		Deprecated int `json:"deprecated_atoms"`
	}
	decodeJSON(t, atdOK(t, sb.Root, "stats"), &stats)
	var crawled struct {
		Atoms map[string]any `json:"atoms"`
	}
	decodeJSON(t, atdOK(t, sb.Root, "crawl"), &crawled)
	var queried []any
	decodeJSON(t, atdOK(t, sb.Root, "query", "-f", "id", "-s", "zzfix"), &queried)
	for command, got := range map[string]int{
		"stats": stats.Total + stats.Deprecated, "crawl": len(crawled.Atoms), "query": len(queried),
	} {
		if got != want {
			t.Errorf("%s counts %d atoms, want %d", command, got, want)
		}
	}
	if stats.Deprecated != 1 {
		t.Errorf("the stray copy hides an atom: %d deprecated", stats.Deprecated)
	}
	wantLine(t, atdOK(t, sb.Root, "check", "--full"), "Summary: 10 atoms")

	lint := atdCmd(t, sb.Root, "lint")
	wantExit(t, lint, 1, "[rule_zzfix_deep]", "src/stray.go:3 @spec-link [[rule_zzfix_stray]]: no atom has this id")
	if strings.Contains(lint.All(), "[rule_zzfix_stray]\n") {
		t.Errorf("lint reads an atom outside the docs path:\n%s", lint.All())
	}
	// A directory named on the command line is read whatever it is.
	wantExit(t, atdCmd(t, sb.Root, "lint", "fixtures/docs"), 1, "[rule_zzfix_stray]")
	wantExit(t, atdCmd(t, sb.Root, "map", "--file", "src/beta.go", "--atom", "rule_zzfix_stray"), 1, "not found")
}

// @test-link [[rule_atd_file_has_one_project]]
func TestAProjectInsideAnotherChangesNoneOfItsAnswers(t *testing.T) {
	t.Parallel()
	sb := testutil.Sandbox(t, "fixture_project")
	commands := [][]string{{"stats"}, {"check", "--full"}, {"links"}, {"lint"}, {"crawl"}, {"search", "--grep", "zzfix_beta"}}
	answers := func() []cliResult {
		var out []cliResult
		for _, args := range commands {
			out = append(out, atdCmd(t, sb.Root, args...))
		}
		return out
	}
	before := answers()

	writeTestFile(t, sb.Root, "src/inner/.atd", `{}`)
	writeTestFile(t, sb.Root, "src/inner/docs/api_zzfix_beta.atom.md", "---\nid: api_zzfix_beta\nstatus: DEPRECATED\n---\n")
	writeTestFile(t, sb.Root, "src/inner/x.go", "package x\n\n// @spec-link [[api_zzfix_beta]]\nfunc X() {}\n// @spec-link [[zz_nope]]\nfunc Y() {}\n")

	for i, after := range answers() {
		if after != before[i] {
			t.Errorf("atd %v changed:\n%s\nwas\n%s", commands[i], after.All(), before[i].All())
		}
	}
}

// The settings of the project a command starts in reach no other one.
//
// @test-link [[rule_atd_project_own_settings]]
// @test-link [[module_atd_projects]]
func TestProjectOptionPicksAListedProjectWithItsOwnSettings(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeTestFile(t, root, ".atd.workspace", `{"workspace_name": "w", "projects": [
		{"name": "app", "path": "app"}, {"name": "lib", "path": "lib", "docs_path": "specs"}]}`)
	writeTestFile(t, root, "app/.atd", `{"docs_path": "intent", "max_depth": 2, "orphan_excluded_types": {"RULE": true}}`)
	writeTestFile(t, root, "app/intent/rule_app.atom.md", "---\nid: rule_app\ntype: RULE\nstatus: STABLE\nlayer: ARCHITECTURE\n---\n")
	writeTestFile(t, root, "lib/specs/rule_lib.atom.md", "---\nid: rule_lib\ntype: RULE\nstatus: STABLE\nlayer: ARCHITECTURE\n---\n")
	writeTestFile(t, root, "lib/specs/rule_used.atom.md", "---\nid: rule_used\ntype: RULE\nstatus: STABLE\nlayer: ARCHITECTURE\n---\n")
	writeTestFile(t, root, "lib/l.go", "package l\n\n// @spec-link [[rule_used]]\nfunc L() {}\n")
	app, lib := filepath.Join(root, "app"), filepath.Join(root, "lib")

	for _, args := range [][]string{{"stats"}, {"crawl"}, {"crawl", "--gaps"}, {"config", "list"}, {"check", "--full"}, {"links"}} {
		inside := atdOK(t, lib, args...)
		for _, from := range []string{app, root} {
			if got := atdOK(t, from, append(args, "-p", "lib")...); got != inside {
				t.Errorf("atd %v -p lib from %s:\n%s\ninside lib:\n%s", args, from, got, inside)
			}
		}
	}
	var stats StatsReport
	decodeJSON(t, atdOK(t, app, "stats", "-p", "lib"), &stats)
	if stats.Project != "lib" || stats.TotalAtoms != 2 || stats.ImplementedTotalCount != 1 || stats.OrphanCount != 1 {
		t.Errorf("lib: %+v", stats)
	}
	decodeJSON(t, atdOK(t, lib, "stats", "-p", "app"), &stats)
	if stats.Project != "app" || stats.TotalAtoms != 1 || stats.OrphanCount != 0 {
		t.Errorf("app: %+v", stats)
	}
	wantExit(t, atdCmd(t, app, "stats", "-p", "zz"), 1, "'zz' not found")
}

// The literal search reads the project's files, by the rule of git.
//
// @test-link [[mechanic_search_grep]]
func TestSearchGrepReadsWhatGitDoesNotIgnore(t *testing.T) {
	t.Parallel()
	sb := testutil.Sandbox(t, "fixture_project")
	const word = "Quokka"
	writeTestFile(t, sb.Root, ".gitignore", "ignored/\n")
	writeTestFile(t, sb.Root, "ignored/a.go", word)
	writeTestFile(t, sb.Root, "rebuild/b.go", word)
	writeTestFile(t, sb.Root, "node_modules/c.go", word)
	if out, err := exec.Command("git", "-C", sb.Root, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	want := "Grep: Found match in node_modules/c.go\nGrep: Found match in rebuild/b.go\n"
	if out := atdOK(t, sb.Root, "search", "--grep", word); !strings.HasPrefix(out, want+"Sweeping") {
		t.Errorf("got\n%s", out)
	}
}
