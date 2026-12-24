package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"atd-tools/config"
	"atd-tools/pkg/exploration"
	"atd-tools/pkg/testutil"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// loadExplorer loads the sandbox's project the way a command does.
func loadExplorer(t *testing.T) *exploration.Explorer {
	t.Helper()
	e := exploration.NewExplorer(config.ProjectRoot(), config.DocsDir())
	if err := e.Load(false); err != nil {
		t.Fatal(err)
	}
	return e
}

// `atd links add` (and `atd update --spec-link`, which calls it) writes the
// tag on the declaration, in the language's comment syntax, and refuses
// what it cannot stand behind.
//
// @test-link [[service_atd_links_add]]
func TestLinksAdd(t *testing.T) {
	sb := testutil.Sandbox(t, "fixture_project")
	gamma := filepath.Join(sb.SrcDir, "gamma.go")
	script := filepath.Join(sb.Root, "tools", "run.py")
	writeFile(t, script, "#!/usr/bin/env python3\nimport os\n\n\ndef main():\n    pass\n\n\ndef other():\n    pass\n")
	compose := filepath.Join(sb.Root, "compose.yaml")
	writeFile(t, compose, "services:\n  web:\n    image: x\n")

	run := func(id, target, kind string) (string, error) {
		res := sb.Run(func() (string, error) { return runLinkAdd(id, target, kind) })
		return res.Output, res.Err
	}

	out, err := run("rule_zzfix_untested", gamma+":Gamma", "spec")
	if err != nil || !strings.Contains(out, "Linked: @spec-link [[rule_zzfix_untested]] on Gamma at src/gamma.go:4") {
		t.Fatalf("add on a Go function: %q, %v", out, err)
	}
	if got := readFile(t, gamma); !strings.Contains(got, "// @spec-link [[mech_zzfix_gamma]]\n// @spec-link [[rule_zzfix_untested]]\nfunc Gamma() int {") {
		t.Errorf("the tag must sit directly above the declaration:\n%s", got)
	}
	if out, err = run("rule_zzfix_untested", gamma+":Gamma", "spec"); err != nil || !strings.Contains(out, "Already linked") {
		t.Errorf("adding twice must change nothing: %q, %v", out, err)
	}

	// Python: a '#' comment, never above the interpreter line; the target
	// is required when the file has several declarations.
	if _, err = run("rule_zzfix_untested", script, "spec"); err == nil || !strings.Contains(err.Error(), "say which one") || !strings.Contains(err.Error(), "tools/run.py:5") {
		t.Errorf("an unclear target must be refused with the list of declarations, got %v", err)
	}
	if _, err = run("rule_zzfix_untested", script+":main", "spec"); err != nil {
		t.Fatalf("add on a Python function: %v", err)
	}
	if got := readFile(t, script); !strings.HasPrefix(got, "#!/usr/bin/env python3\n") || !strings.Contains(got, "\n# @spec-link [[rule_zzfix_untested]]\ndef main():") {
		t.Errorf("Python tag misplaced:\n%s", got)
	}

	// A file without declarations: the tag goes above the given line.
	if out, err = run("rule_zzfix_untested", compose+":2", "spec"); err != nil || !strings.Contains(out, "block: web:") {
		t.Fatalf("add in YAML: %q, %v", out, err)
	}
	if got := readFile(t, compose); got != "services:\n  # @spec-link [[rule_zzfix_untested]]\n  web:\n    image: x\n" {
		t.Errorf("YAML tag misplaced:\n%s", got)
	}

	// An ID typed with its type too many is written as it is.
	if out, err = run("rule_api_zzfix_beta", gamma+":Gamma", "spec"); err != nil || !strings.Contains(out, "Linked: @spec-link [[api_zzfix_beta]] on Gamma") {
		t.Errorf("a redundant type: %q, %v", out, err)
	}
	if got := readFile(t, gamma); !strings.Contains(got, "// @spec-link [[api_zzfix_beta]]\nfunc Gamma()") || strings.Contains(got, "rule_api") {
		t.Errorf("the ID typed was written:\n%s", got)
	}

	before := readFile(t, gamma)
	for name, c := range map[string]struct{ id, target, kind, want string }{
		"unknown atom":      {"rule_zzfix_untestd", gamma + ":Gamma", "spec", "does not exist; no tag written (did you mean 'rule_zzfix_untested'?)"},
		"requirement":       {"req_zzfix_alpha", gamma + ":Gamma", "spec", "REQUIREMENT atom"},
		"no such decl":      {"api_zzfix_beta", gamma + ":Nope", "spec", "no declaration named \"Nope\""},
		"spec in test file": {"api_zzfix_beta", filepath.Join(sb.SrcDir, "gamma_test.go"), "spec", "use --test"},
	} {
		if _, err := run(c.id, c.target, c.kind); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: want an error containing %q, got %v", name, c.want, err)
		}
	}
	if readFile(t, gamma) != before {
		t.Errorf("a refused add must not write")
	}
}

// `atd links` says what each tag is attached to and lists the wrong ones.
//
// @test-link [[service_atd_links]]
func TestLinksListsTagsWithTheirDeclaration(t *testing.T) {
	sb := testutil.Sandbox(t, "fixture_project")
	writeFile(t, filepath.Join(sb.SrcDir, "mixed.go"), "// @spec-link [[api_zzfix_beta]]\n\npackage src\n\n// @spec-link [[rule_zzfix_untested]]\nfunc Tagged() {}\n\nfunc Bare() {}\n\n// @spec-link [[rule_zzfix_nope]]\nfunc Wrong() {}\n")
	res := sb.Run(func() (string, error) {
		e := loadExplorer(t)
		var sb strings.Builder
		sb.WriteString(linksSummary(e))
		sb.WriteString(formatProblems(filterProblems(e.LinkProblems(), []string{"src/mixed.go"}), 0))
		for _, tag := range e.Scans["src/mixed.go"].Tags {
			sb.WriteString(fmt.Sprintf("line %d -> %s\n", tag.Line, tag.Where()))
		}
		return sb.String(), printFileLinks(e, []string{"src/mixed.go"}, false, false)
	})
	if res.Err != nil {
		t.Fatal(res.Err)
	}
	for _, want := range []string{
		"FILE-WIDE", "unknown-atom", "file-wide",
		"src/mixed.go:10 @spec-link [[rule_zzfix_nope]]: no atom has this id",
		"src/mixed.go:1 @spec-link [[api_zzfix_beta]]: file-wide tag",
		"line 5 -> Tagged",
	} {
		if !strings.Contains(res.Output, want) {
			t.Errorf("output lacks %q:\n%s", want, res.Output)
		}
	}
}

// A tag that names no atom is a lint error; file-wide tags and tags on
// atom types that code never links are counted as warnings.
//
// @test-link [[rule_atd_unknown_atom_tags_are_reported]]
// @test-link [[service_atd_lint]]
func TestLintReportsLinkProblems(t *testing.T) {
	sb := testutil.Sandbox(t, "fixture_project")
	writeFile(t, filepath.Join(sb.SrcDir, "bad.go"), "// @spec-link [[api_zzfix_beta]]\n\npackage src\n\n// @spec-link [[api_zzfix_betta]]\nfunc Bad() {}\n\n// @spec-link [[req_zzfix_alpha]]\nfunc Req() {}\n")
	res := sb.Run(func() (string, error) { return runLint(sb.DocsDir) })
	if res.Err == nil {
		t.Fatalf("a tag naming no atom must fail lint:\n%s", res.Output)
	}
	for _, want := range []string{
		"[LINK TAGS]", "src/bad.go:5 @spec-link [[api_zzfix_betta]]: no atom has this id (did you mean [[api_zzfix_beta]]?)",
		"1 file-wide tags", "1 tags link a REQUIREMENT, USER_STORY, VISION or CONTRACT atom outside an end-to-end test",
	} {
		if !strings.Contains(res.Output, want) {
			t.Errorf("lint output lacks %q:\n%s", want, res.Output)
		}
	}

	// Without the unknown atom, misplaced tags alone do not fail lint.
	writeFile(t, filepath.Join(sb.SrcDir, "bad.go"), "// @spec-link [[api_zzfix_beta]]\n\npackage src\n")
	res = sb.Run(func() (string, error) { return runLint(sb.DocsDir) })
	if res.Err != nil || !strings.Contains(res.Output, "1 file-wide tags") {
		t.Errorf("a file-wide tag is a warning, not a lint failure: %v\n%s", res.Err, res.Output)
	}
}

// The pre-commit gate refuses the bad tags a commit adds and leaves alone
// the ones that were already there.
//
// @test-link [[rule_atd_new_link_problems_fail]]
func TestLinksStagedGate(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	sb := testutil.Sandbox(t, "fixture_project")
	old := filepath.Join(sb.SrcDir, "old.go")
	writeFile(t, old, "// @spec-link [[api_zzfix_beta]]\n\npackage src\n\nfunc Old() int {\n\treturn 1\n}\n")
	sb.Git(t)
	git := func(args ...string) {
		c := exec.Command("git", args...)
		c.Dir = sb.Root
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	gate := func() error {
		return sb.Run(func() (string, error) { return "", stagedLinkProblems(loadExplorer(t)) }).Err
	}

	// Editing a file that already has a file-wide tag is not blocked.
	writeFile(t, old, strings.Replace(readFile(t, old), "return 1", "return 2", 1))
	git("add", "-A")
	if err := gate(); err != nil {
		t.Errorf("a pre-existing file-wide tag must not block a commit: %v", err)
	}

	// Adding one is.
	writeFile(t, filepath.Join(sb.SrcDir, "fresh.go"), "// @spec-link [[api_zzfix_beta]]\n\npackage src\n\nfunc Fresh() {}\n")
	git("add", "-A")
	err := gate()
	var ee *ExitError
	if err == nil || !asExit(err, &ee) || ee.Code != 2 {
		t.Fatalf("a new file-wide tag must block the commit with exit 2, got %v", err)
	}

	// On its declaration, it passes.
	writeFile(t, filepath.Join(sb.SrcDir, "fresh.go"), "package src\n\n// @spec-link [[api_zzfix_beta]]\nfunc Fresh() {}\n")
	git("add", "-A")
	if err := gate(); err != nil {
		t.Errorf("a tag on its declaration must pass: %v", err)
	}
}

func asExit(err error, target **ExitError) bool {
	ee, ok := err.(*ExitError)
	if ok {
		*target = ee
	}
	return ok
}

// `atd links move` moves a file-wide tag only when the file has a single
// declaration, and an explicit move goes where it is told.
//
// @test-link [[service_atd_links_move]]
func TestLinksMove(t *testing.T) {
	sb := testutil.Sandbox(t, "fixture_project")
	single := filepath.Join(sb.SrcDir, "single.go")
	writeFile(t, single, "// The single thing.\n// @spec-link [[api_zzfix_beta]]\n// @spec-link [[req_zzfix_alpha]]\n\npackage src\n\n// Single does.\nfunc Single() {}\n")
	several := filepath.Join(sb.SrcDir, "several.go")
	writeFile(t, several, "// @spec-link [[rule_zzfix_untested]]\n\npackage src\n\nfunc One() {}\n\ntype Two struct{}\n\nfunc (t *Two) Run() {}\n")

	res := sb.Run(func() (string, error) {
		e := loadExplorer(t)
		props := proposeMoves(e, nil)
		var lines []string
		for _, p := range props {
			lines = append(lines, p.Tag.File+" "+p.Tag.ID+" -> "+strings.Join(p.Targets, ",")+" | "+p.Rule+p.Reason)
		}
		moved, failed := applyMoves(e, props)
		if moved != 1 || failed != 0 {
			t.Errorf("moved %d, failed %d; want 1, 0", moved, failed)
		}
		return strings.Join(lines, "\n"), nil
	})
	for _, want := range []string{
		"src/single.go api_zzfix_beta -> Single | only-declaration",
		"src/single.go req_zzfix_alpha ->  | REQUIREMENT atoms are not linked from code",
		"src/several.go rule_zzfix_untested ->  | 3 declarations",
	} {
		if !strings.Contains(res.Output, want) {
			t.Errorf("proposals lack %q:\n%s", want, res.Output)
		}
	}
	if got := readFile(t, single); got != "// The single thing.\n// @spec-link [[req_zzfix_alpha]]\n\npackage src\n\n// Single does.\n// @spec-link [[api_zzfix_beta]]\nfunc Single() {}\n" {
		t.Errorf("single.go after --write:\n%s", got)
	}
	if got := readFile(t, several); !strings.HasPrefix(got, "// @spec-link [[rule_zzfix_untested]]\n") {
		t.Errorf("a tag atd is unsure about must stay where it is:\n%s", got)
	}

	res = sb.Run(func() (string, error) {
		return "", explicitMove(loadExplorer(t), "src/several.go", "rule_zzfix_untested", []string{"One", "Run"})
	})
	if res.Err != nil {
		t.Fatalf("explicit move: %v", res.Err)
	}
	if got := readFile(t, several); got != "\npackage src\n\n// @spec-link [[rule_zzfix_untested]]\nfunc One() {}\n\ntype Two struct{}\n\n// @spec-link [[rule_zzfix_untested]]\nfunc (t *Two) Run() {}\n" {
		t.Errorf("several.go after the explicit move:\n%q", got)
	}
}
