package coverage

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"atd-tools/pkg/testutil"
)

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	c := exec.Command("git", args...)
	c.Dir = dir
	c.Env = append(os.Environ(), // a machine may have no git identity
		"GIT_AUTHOR_NAME=atd-testutil", "GIT_AUTHOR_EMAIL=atd-testutil@example.com",
		"GIT_COMMITTER_NAME=atd-testutil", "GIT_COMMITTER_EMAIL=atd-testutil@example.com",
	)
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func runCheck(t *testing.T, sb *testutil.SB, o Options) *Result {
	t.Helper()
	var res *Result
	out := sb.Run(func() (string, error) {
		o.DocsDir = sb.DocsDir
		r, err := Run(o)
		res = r
		if err != nil {
			return "", err
		}
		return r.Text, nil
	})
	if out.Err != nil {
		t.Fatalf("check %+v: %v", o, out.Err)
	}
	return res
}

// One command must cover work in every state: committed since the base,
// staged, modified and not staged, and untracked, tests included.
//
// @test-link [[specification_atd_check_scope]]
// @test-link [[service_atd_check]]
func TestCheckSinceCoversEveryState(t *testing.T) {
	sb := testutil.Sandbox(t, "fixture_project")
	sb.Git(t)
	root := sb.Root
	gitIn(t, root, "tag", "start")

	// Committed: gamma.go's tagged function.
	gamma := filepath.Join(sb.SrcDir, "gamma.go")
	b, _ := os.ReadFile(gamma)
	write(t, gamma, strings.Replace(string(b), "return 7", "return 8", 1))
	gitIn(t, root, "commit", "-qam", "gamma")
	// Staged: the test of beta.
	betaTest := filepath.Join(sb.SrcDir, "beta_test.go")
	b, _ = os.ReadFile(betaTest)
	write(t, betaTest, strings.Replace(string(b), "42", "43", 1))
	gitIn(t, root, "add", "-A")
	// Unstaged: an atom file.
	orphan := filepath.Join(sb.DocsDir, "mech_zzfix_orphan.atom.md")
	b, _ = os.ReadFile(orphan)
	write(t, orphan, string(b)+"\nMore.\n")
	// Untracked: a new source file with a tag on a declaration.
	write(t, filepath.Join(sb.SrcDir, "fresh.go"), "package src\n\n// @spec-link [[rule_zzfix_untested]]\nfunc Fresh() {}\n\nfunc Bare() {}\n")

	res := runCheck(t, sb, Options{Since: "start"})
	for _, want := range []string{
		"changes since start", "4 files (1 committed, 1 staged, 1 unstaged, 1 untracked)",
		"2 source, 1 test, 1 atom", "mech_zzfix_gamma", "api_zzfix_beta", "mech_zzfix_orphan", "rule_zzfix_untested",
		"    Gamma -> mech_zzfix_gamma", "mech_zzfix_orphan.atom.md (atom edited)", "Changed declarations no tag covers: 1 in 1 files",
	} {
		if !strings.Contains(res.Text, want) {
			t.Errorf("report lacks %q:\n%s", want, res.Text)
		}
	}
	if res.Exit != ExitOK {
		t.Errorf("exit = %d, want 0:\n%s", res.Exit, res.Text)
	}

	// Plain check sees what is not committed, and nothing else.
	plain := runCheck(t, sb, Options{})
	if strings.Contains(plain.Text, "mech_zzfix_gamma") || !strings.Contains(plain.Text, "api_zzfix_beta") || !strings.Contains(plain.Text, "0 committed") {
		t.Errorf("plain check must cover staged, unstaged and untracked work only:\n%s", plain.Text)
	}
	if u := runCheck(t, sb, Options{Untagged: true}); !strings.Contains(u.Text, "src/fresh.go:6 Bare") {
		t.Errorf("--untagged must list the uncovered declaration:\n%s", u.Text)
	}
}

// Only the declarations a change touched bring their atoms in; a file-wide
// tag stands for the whole file.
//
// @test-link [[specification_atd_check_scope]]
func TestCheckScopeIsPerDeclaration(t *testing.T) {
	sb := testutil.Sandbox(t, "fixture_project")
	write(t, filepath.Join(sb.SrcDir, "two.go"), "package src\n\n// @spec-link [[mech_zzfix_gamma]]\nfunc One() int {\n\treturn 1\n}\n\n// @spec-link [[rule_zzfix_untested]]\nfunc Two() int {\n\treturn 2\n}\n")
	write(t, filepath.Join(sb.SrcDir, "wide.go"), "// @spec-link [[api_zzfix_beta]]\n\npackage src\n\nfunc Wide() int {\n\treturn 1\n}\n")
	sb.Git(t)
	two := filepath.Join(sb.SrcDir, "two.go")
	b, _ := os.ReadFile(two)
	write(t, two, strings.Replace(string(b), "return 2", "return 22", 1))
	wide := filepath.Join(sb.SrcDir, "wide.go")
	b, _ = os.ReadFile(wide)
	write(t, wide, strings.Replace(string(b), "return 1", "return 11", 1))

	res := runCheck(t, sb, Options{})
	if strings.Contains(res.Text, "mech_zzfix_gamma") || !strings.Contains(res.Text, "rule_zzfix_untested") {
		t.Errorf("only Two() changed, so only its atom is in scope:\n%s", res.Text)
	}
	if !strings.Contains(res.Text, "    (file-wide tags) -> api_zzfix_beta") {
		t.Errorf("a file-wide tag must bring its atom in on any change to the file:\n%s", res.Text)
	}
	if !strings.Contains(res.Text, "Not shown: 1 atoms") {
		t.Errorf("the report must say an atom of the changed file was left out:\n%s", res.Text)
	}
	if !strings.Contains(res.Text, "1 link problems were already in the changed files") || res.Exit != ExitOK {
		t.Errorf("a file-wide tag that predates the change is noted, not failed (exit %d):\n%s", res.Exit, res.Text)
	}
	if whole := runCheck(t, sb, Options{WholeFiles: true}); !strings.Contains(whole.Text, "mech_zzfix_gamma") {
		t.Errorf("--whole-files must include every atom of a changed file:\n%s", whole.Text)
	}
}

// An empty scope is not a pass: the text says so and the exit status is 3.
//
// @test-link [[rule_atd_check_empty_scope_is_not_a_pass]]
func TestCheckEmptyScopeIsNotAPass(t *testing.T) {
	sb := testutil.Sandbox(t, "fixture_project")
	sb.Git(t)
	res := runCheck(t, sb, Options{})
	if res.Exit != ExitEmpty || !strings.Contains(res.Text, "NOTHING CHECKED") || !strings.Contains(res.Text, "atd check --since <base>") {
		t.Errorf("clean tree: exit %d, text:\n%s", res.Exit, res.Text)
	}
	if strings.Contains(res.Text, "OK") {
		t.Errorf("an empty scope must not print anything that reads as a pass:\n%s", res.Text)
	}
	// A changed file that no atom is linked from: still nothing checked.
	write(t, filepath.Join(sb.Root, "notes.txt"), "x\n")
	res = runCheck(t, sb, Options{})
	if res.Exit != ExitEmpty || !strings.Contains(res.Text, "1 files") || !strings.Contains(res.Text, "none of the changed files") {
		t.Errorf("unlinked change: exit %d, text:\n%s", res.Exit, res.Text)
	}
}

// --strict is opt-in: without it a gap is reported with exit 0.
//
// @test-link [[rule_atd_check_strict_is_opt_in]]
func TestCheckStrictIsOptIn(t *testing.T) {
	sb := testutil.Sandbox(t, "fixture_project")
	if res := runCheck(t, sb, Options{AtomID: "rule_zzfix_untested"}); res.Exit != ExitOK || !strings.Contains(res.Text, "NO_TESTS") {
		t.Errorf("without --strict a gap is shown and the exit is 0, got %d:\n%s", res.Exit, res.Text)
	}
	if res := runCheck(t, sb, Options{AtomID: "rule_zzfix_untested", Strict: true}); res.Exit != ExitFindings || !strings.Contains(res.Text, "FAIL (--strict)") {
		t.Errorf("--strict must fail on NO_TESTS, got %d:\n%s", res.Exit, res.Text)
	}
	if res := runCheck(t, sb, Options{AtomID: "api_zzfix_beta", Strict: true}); res.Exit != ExitOK || !strings.Contains(res.Text, "PASS (--strict)") {
		t.Errorf("--strict must pass a covered atom, got %d:\n%s", res.Exit, res.Text)
	}
	// A REQUIREMENT is never linked from code: it is N/A, not a gap.
	if res := runCheck(t, sb, Options{AtomID: "req_zzfix_alpha", Strict: true}); res.Exit != ExitOK || !strings.Contains(res.Text, "N/A") {
		t.Errorf("a REQUIREMENT must be N/A and pass --strict, got %d:\n%s", res.Exit, res.Text)
	}
}

// --file gives one answer however the path is spelled, and works on tests.
//
// @test-link [[rule_atd_paths_any_spelling]]
func TestCheckFileAnySpelling(t *testing.T) {
	sb := testutil.Sandbox(t, "fixture_project")
	want := runCheck(t, sb, Options{File: "src/beta.go"}).Text
	if !strings.Contains(want, "api_zzfix_beta") {
		t.Fatalf("src/beta.go must list its atom:\n%s", want)
	}
	for _, p := range []string{"./src/beta.go", filepath.Join(sb.Root, "src", "beta.go"), "src/../src/beta.go"} {
		if got := runCheck(t, sb, Options{File: p}).Text; got != want {
			t.Errorf("--file %s differs from --file src/beta.go:\n%s", p, got)
		}
	}
	if res := runCheck(t, sb, Options{File: "src/beta_test.go"}); !strings.Contains(res.Text, "api_zzfix_beta") || res.Exit != ExitOK {
		t.Errorf("--file on a test file must list the atoms its @test-link tags name:\n%s", res.Text)
	}
}

// A tag the change adds that is wrong fails the check; the same tag, when
// it was already there, is only noted.
//
// @test-link [[rule_atd_new_link_problems_fail]]
// @test-link [[rule_atd_unknown_atom_tags_are_reported]]
func TestCheckFailsOnLinkProblemsTheChangeAdds(t *testing.T) {
	sb := testutil.Sandbox(t, "fixture_project")
	sb.Git(t)
	write(t, filepath.Join(sb.SrcDir, "bad.go"), "// @spec-link [[api_zzfix_beta]]\n\npackage src\n\n// @spec-link [[no_such_atom]]\nfunc Bad() {}\n\n// @spec-link [[req_zzfix_alpha]]\nfunc Req() {}\n")
	res := runCheck(t, sb, Options{})
	if res.Exit != ExitFindings {
		t.Errorf("exit = %d, want 2:\n%s", res.Exit, res.Text)
	}
	for _, want := range []string{"3 link problems introduced by this change", "src/bad.go:1", "file-wide tag", "src/bad.go:5", "no atom has this id", "src/bad.go:8", "REQUIREMENT atoms are linked from end-to-end tests only"} {
		if !strings.Contains(res.Text, want) {
			t.Errorf("report lacks %q:\n%s", want, res.Text)
		}
	}
}

// A change that takes a link away brings the atom it linked into scope,
// says the link was removed, and the atom counts under --strict: deleting
// a tag, deleting the declaration that carried it, deleting a whole source
// file, deleting a whole test file.
//
// @test-link [[rule_atd_removed_links_are_in_scope]]
func TestCheckSinceSeesRemovedLinks(t *testing.T) {
	gamma := "package src\n\n// @spec-link [[mech_zzfix_gamma]]\nfunc Gamma() int {\n\treturn 7\n}\n"
	cases := []struct {
		name   string
		change func(t *testing.T, root string)
		atom   string
		says   []string
		status string
	}{
		{"tag deleted", func(t *testing.T, root string) {
			write(t, filepath.Join(root, "src", "gamma.go"), strings.Replace(gamma, "// @spec-link [[mech_zzfix_gamma]]\n", "", 1))
		}, "mech_zzfix_gamma", []string{"src/gamma.go: @spec-link [[mech_zzfix_gamma]] was on Gamma (tag or declaration deleted)"}, "NO_IMPL"},
		{"declaration deleted", func(t *testing.T, root string) {
			write(t, filepath.Join(root, "src", "gamma.go"), "package src\n")
			gitIn(t, root, "rm", "-q", "src/gamma_test.go")
		}, "mech_zzfix_gamma", []string{"src/gamma.go: @spec-link [[mech_zzfix_gamma]] was on Gamma (tag or declaration deleted)", "src/gamma_test.go: @test-link [[mech_zzfix_gamma]] was on TestGamma (file deleted)"}, "NO_IMPL"},
		{"source file deleted, committed", func(t *testing.T, root string) {
			gitIn(t, root, "rm", "-q", "src/untested.go")
			gitIn(t, root, "commit", "-qm", "drop")
		}, "rule_zzfix_untested", []string{"src/untested.go: @spec-link [[rule_zzfix_untested]]", "(file deleted)"}, "NO_IMPL"},
		{"test file deleted, not staged", func(t *testing.T, root string) {
			if err := os.Remove(filepath.Join(root, "src", "gamma_test.go")); err != nil {
				t.Fatal(err)
			}
		}, "mech_zzfix_gamma", []string{"src/gamma_test.go: @test-link [[mech_zzfix_gamma]] was on TestGamma (file deleted)"}, "NO_TESTS"},
		{"one of two links deleted", func(t *testing.T, root string) {
			p := filepath.Join(root, "src", "beta.go")
			b, _ := os.ReadFile(p)
			i := strings.Index(string(b), "// @spec-link [[api_zzfix_beta]]\nfunc BetaHelper")
			write(t, p, string(b)[:i])
		}, "api_zzfix_beta", []string{"src/beta.go: @spec-link [[api_zzfix_beta]] was on BetaHelper"}, "OK"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			sb := testutil.Sandbox(t, "fixture_project")
			sb.Git(t)
			gitIn(t, sb.Root, "tag", "start")
			c.change(t, sb.Root)
			res := runCheck(t, sb, Options{Since: "start"})
			if !strings.Contains(res.Text, "Links removed by this change") {
				t.Fatalf("the report must say a link was removed:\n%s", res.Text)
			}
			for _, s := range c.says {
				if !strings.Contains(res.Text, s) {
					t.Errorf("report lacks %q:\n%s", s, res.Text)
				}
			}
			row := ""
			for _, r := range res.Report.Rows {
				if r.AtomID == c.atom {
					row = r.Status
				}
			}
			if row != c.status {
				t.Errorf("atom %s must be in scope with status %s, got %q:\n%s", c.atom, c.status, row, res.Text)
			}
			if res.Exit != ExitOK {
				t.Errorf("without --strict a removed link does not fail the check (exit %d)", res.Exit)
			}
			strict := runCheck(t, sb, Options{Since: "start", Strict: true})
			want := ExitFindings
			if c.status == "OK" {
				want = ExitOK
			}
			if strict.Exit != want {
				t.Errorf("--strict exit = %d, want %d:\n%s", strict.Exit, want, strict.Text)
			}
		})
	}
}

// Renaming a tagged declaration, moving its tag from the file header onto
// it, or renaming the file removes no link.
//
// @test-link [[rule_atd_removed_links_are_in_scope]]
func TestCheckSinceDoesNotInventRemovedLinks(t *testing.T) {
	sb := testutil.Sandbox(t, "fixture_project")
	write(t, filepath.Join(sb.SrcDir, "wide.go"), "// @spec-link [[rule_zzfix_untested]]\n\npackage src\n\nfunc Wide() {}\n")
	sb.Git(t)
	gitIn(t, sb.Root, "tag", "start")
	write(t, filepath.Join(sb.SrcDir, "gamma.go"), "package src\n\n// @spec-link [[mech_zzfix_gamma]]\nfunc GammaRenamed() int {\n\treturn 7\n}\n")
	write(t, filepath.Join(sb.SrcDir, "wide.go"), "package src\n\n// @spec-link [[rule_zzfix_untested]]\nfunc Wide() {}\n")
	gitIn(t, sb.Root, "mv", "src/beta.go", "src/beta_moved.go")
	res := runCheck(t, sb, Options{Since: "start"})
	if strings.Contains(res.Text, "Links removed by this change") || strings.Contains(res.Text, "link removed") {
		t.Errorf("no link was removed:\n%s", res.Text)
	}
}

// Renaming a file, or changing its mode, writes none of its lines: the bad
// tags it already held are not the change's, though its atoms are in scope.
//
// @test-link [[rule_atd_new_link_problems_fail]]
func TestRenamedFileDoesNotAddItsOldTags(t *testing.T) {
	sb := testutil.Sandbox(t, "fixture_project")
	write(t, filepath.Join(sb.SrcDir, "wide.go"), "// @spec-link [[rule_zzfix_untested]]\n\npackage src\n\nfunc Wide() {}\n")
	sb.Git(t)
	gitIn(t, sb.Root, "mv", "src/wide.go", "src/wide_moved.go")
	res := runCheck(t, sb, Options{Staged: true})
	if res.Exit != ExitOK || !strings.Contains(res.Text, "rule_zzfix_untested") {
		t.Errorf("a pure rename: exit %d, want %d with the atom in scope\n%s", res.Exit, ExitOK, res.Text)
	}
	write(t, filepath.Join(sb.SrcDir, "wide_moved.go"), "// @spec-link [[rule_zzfix_untested]]\n// @spec-link [[mech_zzfix_gamma]]\n\npackage src\n\nfunc Wide() {}\n")
	gitIn(t, sb.Root, "add", "-A")
	if res = runCheck(t, sb, Options{Staged: true}); res.Exit != ExitFindings {
		t.Errorf("a rename that adds a file-wide tag: exit %d, want %d\n%s", res.Exit, ExitFindings, res.Text)
	}
}

// Deleting lines writes none: a bad tag that sat next to them is not the
// change's. A tag left without its declaration by the deletion is.
//
// @test-link [[rule_atd_new_link_problems_fail]]
func TestDeletedLinesDoNotAddTheTagsBesideThem(t *testing.T) {
	sb := testutil.Sandbox(t, "fixture_project")
	file := filepath.Join(sb.SrcDir, "seam.go")
	write(t, file, "// Package src.\n// @spec-link [[rule_zzfix_untested]]\n// a line to delete\n\npackage src\n\n// @spec-link [[mech_zzfix_gamma]]\nfunc Seam() {}\n")
	sb.Git(t)

	write(t, file, "// Package src.\n// @spec-link [[rule_zzfix_untested]]\n\npackage src\n\n// @spec-link [[mech_zzfix_gamma]]\nfunc Seam() {}\n")
	gitIn(t, sb.Root, "add", "-A")
	if res := runCheck(t, sb, Options{Staged: true}); res.Exit != ExitOK {
		t.Errorf("a deletion beside an old file-wide tag: exit %d, want %d\n%s", res.Exit, ExitOK, res.Text)
	}

	write(t, file, "// Package src.\n// @spec-link [[rule_zzfix_untested]]\n// a line to delete\n\npackage src\n\n// @spec-link [[mech_zzfix_gamma]]\n")
	gitIn(t, sb.Root, "add", "-A")
	res := runCheck(t, sb, Options{Staged: true})
	if res.Exit != ExitFindings || !strings.Contains(res.Text, "seam.go:7") || strings.Contains(res.Text, "seam.go:2 ") {
		t.Errorf("a deletion that strands a tag: exit %d, want %d naming line 7 only\n%s", res.Exit, ExitFindings, res.Text)
	}
}
