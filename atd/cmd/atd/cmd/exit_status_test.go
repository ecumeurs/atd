package cmd

// The commands as a user runs them: each call is a separate process, so the
// exit status is the one the shell sees, and no flag, working directory or
// loaded configuration is shared between tests. The process is this test
// binary, which TestMain turns into atd.

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"atd-tools/pkg/testutil"
)

const runAsCLI = "ATD_TEST_RUN_AS_CLI"

func TestMain(m *testing.M) {
	if os.Getenv(runAsCLI) == "1" {
		Execute()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

type cliResult struct {
	Out, Err string
	Code     int
}

func (r cliResult) All() string { return r.Out + r.Err }

// atdCmd runs one atd command in dir, with an empty home directory and no
// user git configuration.
func atdCmd(t *testing.T, dir string, args ...string) cliResult {
	t.Helper()
	return atdStdin(t, dir, "", args...)
}

func atdStdin(t *testing.T, dir, stdin string, args ...string) cliResult {
	t.Helper()
	return atdHome(t, dir, t.TempDir(), stdin, args...)
}

// atdHome runs atd with a home directory the caller can look into afterwards.
func atdHome(t *testing.T, dir, home, stdin string, args ...string) cliResult {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	c := exec.Command(self, args...)
	c.Dir = dir
	c.Env = append(os.Environ(), runAsCLI+"=1", "HOME="+home,
		"XDG_CACHE_HOME="+filepath.Join(home, ".cache"), "XDG_CONFIG_HOME="+filepath.Join(home, ".config"),
		"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	c.Stdin = strings.NewReader(stdin)
	var out, errOut bytes.Buffer
	c.Stdout, c.Stderr = &out, &errOut
	res := cliResult{}
	if err := c.Run(); err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			t.Fatalf("running atd %v: %v", args, err)
		}
		res.Code = exit.ExitCode()
	}
	res.Out, res.Err = out.String(), errOut.String()
	return res
}

// atdOK runs a command that has to succeed and returns its standard output.
func atdOK(t *testing.T, dir string, args ...string) string {
	t.Helper()
	r := atdCmd(t, dir, args...)
	if r.Code != 0 {
		t.Fatalf("atd %v: exit %d\n%s", args, r.Code, r.All())
	}
	return r.Out
}

// wantExit checks a command's status and that each text is in its output.
func wantExit(t *testing.T, r cliResult, code int, texts ...string) {
	t.Helper()
	if r.Code != code {
		t.Errorf("exit status = %d, want %d\n%s", r.Code, code, r.All())
	}
	for _, s := range texts {
		if !strings.Contains(r.All(), s) {
			t.Errorf("output does not contain %q:\n%s", s, r.All())
		}
	}
}

func writeTestFile(t *testing.T, root, rel, content string) {
	t.Helper()
	path := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readTestFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// editTestFile replaces one passage of a file, which has to be there.
func editTestFile(t *testing.T, root, rel, old, new string) {
	t.Helper()
	path := filepath.Join(root, rel)
	content := readTestFile(t, path)
	if !strings.Contains(content, old) {
		t.Fatalf("%s does not contain %q", rel, old)
	}
	writeTestFile(t, root, rel, strings.Replace(content, old, new, 1))
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	c := exec.Command("git", append([]string{"-c", "user.name=atd-test", "-c", "user.email=atd-test@example.com"}, args...)...)
	c.Dir = dir
	c.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// gitProject is the fixture project, committed.
func gitProject(t *testing.T) *testutil.SB {
	t.Helper()
	sb := testutil.Sandbox(t, "fixture_project")
	sb.Git(t)
	return sb
}

// fileWideTag is a source file whose only tag is in its header.
const fileWideTag = "// @spec-link [[api_zzfix_beta]]\n\npackage src\n\nfunc Loose() {}\n"

// @test-link [[service_atd_check]]
// @test-link [[rule_atd_check_empty_scope_is_not_a_pass]]
func TestExitStatusCheck(t *testing.T) {
	t.Parallel()

	t.Run("nothing_changed_is_3", func(t *testing.T) {
		t.Parallel()
		sb := gitProject(t)
		wantExit(t, atdCmd(t, sb.Root, "check"), 3, "NOTHING CHECKED")
		wantExit(t, atdCmd(t, sb.Root, "check", "--since", "HEAD"), 3, "NOTHING CHECKED")
		wantExit(t, atdCmd(t, sb.Root, "check", "--file", "docs/vision_zzfix.atom.md"), 3, "NOTHING CHECKED")
	})

	t.Run("no_atom_is_3", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		writeTestFile(t, root, ".atd", `{"docs_path":"docs/"}`)
		writeTestFile(t, root, "docs/.keep", "")
		wantExit(t, atdCmd(t, root, "check", "--full"), 3, "NOTHING CHECKED")
	})

	t.Run("covered_change_is_0", func(t *testing.T) {
		t.Parallel()
		sb := gitProject(t)
		editTestFile(t, sb.Root, "src/beta.go", "return 42", "return 43")
		wantExit(t, atdCmd(t, sb.Root, "check"), 0, "1 unstaged", "api_zzfix_beta")
	})

	t.Run("wrong_tag_added_is_2", func(t *testing.T) {
		t.Parallel()
		sb := gitProject(t)
		writeTestFile(t, sb.Root, "src/loose.go", fileWideTag)
		wantExit(t, atdCmd(t, sb.Root, "check"), 2, "file-wide", "src/loose.go")
	})

	t.Run("wrong_tag_in_an_empty_scope_is_2", func(t *testing.T) {
		t.Parallel()
		sb := gitProject(t)
		writeTestFile(t, sb.Root, "src/nope.go", "package src\n\n// @spec-link [[api_zzfix_nope]]\nfunc Nope() {}\n")
		wantExit(t, atdCmd(t, sb.Root, "check"), 2, "NOTHING CHECKED", "api_zzfix_nope")
	})

	t.Run("could_not_run_is_1", func(t *testing.T) {
		t.Parallel()
		sb := gitProject(t)
		wantExit(t, atdCmd(t, sb.Root, "check", "--since", "no-such-base"), 1, "no-such-base")
		wantExit(t, atdCmd(t, sb.Root, "check", "--full", "--staged"), 1)
		wantExit(t, atdCmd(t, sb.Root, "check", "--atom", "api_zzfix_nope"), 1, "api_zzfix_nope")
		wantExit(t, atdCmd(t, sb.Root, "check", "--no-such-flag"), 1, "no-such-flag")
		plain := testutil.Sandbox(t, "fixture_project")
		wantExit(t, atdCmd(t, plain.Root, "check"), 1)
	})
}

// @test-link [[rule_atd_check_strict_is_opt_in]]
func TestExitStatusCheckStrict(t *testing.T) {
	t.Parallel()
	sb := gitProject(t)
	// Implemented, never tested.
	editTestFile(t, sb.Root, "src/untested.go", "return true", "return false")

	wantExit(t, atdCmd(t, sb.Root, "check", "--since", "HEAD"), 0, "rule_zzfix_untested", "NO_TESTS")
	wantExit(t, atdCmd(t, sb.Root, "check", "--since", "HEAD", "--strict"), 2, "rule_zzfix_untested")
	wantExit(t, atdCmd(t, sb.Root, "check", "--atom", "api_zzfix_beta", "--strict"), 0, "OK")
	wantExit(t, atdCmd(t, sb.Root, "check", "--atom", "vision_zzfix", "--strict"), 0, "N/A")
}

// @test-link [[rule_atd_new_link_problems_fail]]
// @test-link [[service_atd_links]]
func TestExitStatusLinkProblems(t *testing.T) {
	t.Parallel()

	t.Run("clean_is_0", func(t *testing.T) {
		t.Parallel()
		sb := gitProject(t)
		wantExit(t, atdCmd(t, sb.Root, "links", "--problems"), 0, "No link problems.")
		wantExit(t, atdCmd(t, sb.Root, "links", "--staged"), 0)
	})

	t.Run("staged_header_tag_is_2", func(t *testing.T) {
		t.Parallel()
		sb := gitProject(t)
		writeTestFile(t, sb.Root, "src/loose.go", fileWideTag)
		wantExit(t, atdCmd(t, sb.Root, "links", "--staged"), 0)
		runGit(t, sb.Root, "add", "src/loose.go")
		wantExit(t, atdCmd(t, sb.Root, "links", "--staged"), 2, "file-wide", "src/loose.go")
		wantExit(t, atdCmd(t, sb.Root, "check", "--staged"), 2, "file-wide")

		editTestFile(t, sb.Root, "src/loose.go", "// @spec-link [[api_zzfix_beta]]\n\n", "")
		editTestFile(t, sb.Root, "src/loose.go", "func Loose", "// @spec-link [[api_zzfix_beta]]\nfunc Loose")
		runGit(t, sb.Root, "add", "src/loose.go")
		wantExit(t, atdCmd(t, sb.Root, "links", "--staged"), 0)
	})

	t.Run("old_wrong_tag_does_not_block", func(t *testing.T) {
		t.Parallel()
		sb := testutil.Sandbox(t, "fixture_project")
		writeTestFile(t, sb.Root, "src/loose.go", fileWideTag)
		sb.Git(t)
		editTestFile(t, sb.Root, "src/loose.go", "func Loose() {}", "func Loose() { println() }")
		runGit(t, sb.Root, "add", "src/loose.go")
		wantExit(t, atdCmd(t, sb.Root, "links", "--staged"), 0)
		// The file's tag is old: check counts it and does not fail on it.
		if r := atdCmd(t, sb.Root, "check"); r.Code == 2 {
			t.Errorf("check failed on an old wrong tag:\n%s", r.All())
		}
		wantExit(t, atdCmd(t, sb.Root, "links", "--problems"), 2, "file-wide", "src/loose.go")
	})

	t.Run("tag_left_without_its_declaration_is_2", func(t *testing.T) {
		t.Parallel()
		sb := gitProject(t)
		editTestFile(t, sb.Root, "src/gamma.go", "func Gamma() int {\n\treturn 7\n}\n", "")
		wantExit(t, atdCmd(t, sb.Root, "check"), 2, "file-wide", "src/gamma.go")
	})
}

// @test-link [[rule_atd_update_passage_must_match_once]]
func TestExitStatusUpdatePassage(t *testing.T) {
	t.Parallel()
	sb := testutil.Sandbox(t, "fixture_project")
	atomPath := filepath.Join(sb.DocsDir, "req_zzfix_draft.atom.md")
	editTestFile(t, sb.Root, "docs/req_zzfix_draft.atom.md", "## INTENT\n",
		"## INTENT\nExpired sessions get a 401.\nBad tokens get a 401.\n")
	before := readTestFile(t, atomPath)
	update := func(args ...string) cliResult {
		return atdCmd(t, sb.Root, append([]string{"update", "-f", atomPath}, args...)...)
	}
	unchanged := func() {
		t.Helper()
		if got := readTestFile(t, atomPath); got != before {
			t.Errorf("a refused update changed the file:\n%s", got)
		}
	}

	// Twice: every line that holds it is listed.
	r := update("--replace", "a 401", "--with", "a 403")
	wantExit(t, r, 1)
	for _, line := range lineNumbers(before, "a 401") {
		if !strings.Contains(r.All(), line) {
			t.Errorf("the message does not list line %s:\n%s", line, r.All())
		}
	}
	unchanged()

	// Missing: the closest line is shown, and the passage that does match
	// is not replaced either.
	r = update("--replace", "Bad tokens", "--with", "Old tokens",
		"--replace", "Expired sesions get a 402.", "--with", "x")
	wantExit(t, r, 1, "Expired sessions get a 401.", lineNumbers(before, "Expired sessions")[0])
	unchanged()

	// A refused --set given in the same call: nothing is replaced.
	wantExit(t, update("--replace", "Bad tokens", "--with", "Old tokens", "--set", "status=WRONG"), 1, "WRONG")
	unchanged()

	// The same edit as a script on standard input, matching once.
	script := "@@@ old\nBad tokens get a 401.\n@@@ new\nBad tokens get a 403.\n"
	wantExit(t, atdStdin(t, sb.Root, script, "update", "-f", atomPath, "--edit", "-"), 0)
	want := strings.Replace(before, "Bad tokens get a 401.", "Bad tokens get a 403.", 1)
	if got := readTestFile(t, atomPath); got != want {
		t.Errorf("the replacement changed more or less than the passage:\n%s", got)
	}
}

// lineNumbers returns the numbers of the lines holding s, as text.
func lineNumbers(content, s string) []string {
	var out []string
	for i, line := range strings.Split(content, "\n") {
		if strings.Contains(line, s) {
			out = append(out, strconv.Itoa(i+1))
		}
	}
	return out
}

func TestExitStatusOtherCommands(t *testing.T) {
	t.Parallel()
	sb := gitProject(t)

	wantExit(t, atdCmd(t, sb.Root, "lint"), 0, "All atoms passed structural validation.")
	writeTestFile(t, sb.Root, "src/unknown.go", "package src\n\n// @spec-link [[api_zzfix_nope]]\nfunc Nope() {}\n")
	wantExit(t, atdCmd(t, sb.Root, "lint"), 1, "api_zzfix_nope")
	wantExit(t, atdCmd(t, sb.Root, "trace", "api_zzfix_nope"), 1, "api_zzfix_nope")
	wantExit(t, atdCmd(t, sb.Root, "no-such-command"), 1, "no-such-command")
}
