package cmd

// What an ID means, asked through the commands: in the file's own project, in
// another one, and wherever the project stands in a workspace.

import (
	"fmt"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

type sourceFiles map[string]string

func (files sourceFiles) write(t *testing.T, root string) {
	t.Helper()
	for rel, content := range files {
		writeTestFile(t, root, rel, content)
	}
}

func atomOf(id, atomType, layer, status, parents, dependents string) string {
	return fmt.Sprintf("---\nid: %s\nhuman_name: \"%s\"\ntype: %s\nlayer: %s\nversion: 1.0\nstatus: %s\npriority: 3\ntags: [zz]\nparents:%s\ndependents:%s\n---\n\n"+
		"## INTENT\nWhy.\n\n## THE RULE / LOGIC\nWhat.\n\n## TECHNICAL INTERFACE\nWhere.\n\n## EXPECTATION\nHow.\n",
		id, id, atomType, layer, status, parents, dependents)
}

func refList(ids ...string) string {
	list := ""
	for _, id := range ids {
		list += "\n  - [[" + id + "]]"
	}
	if list == "" {
		return " []"
	}
	return list
}

// Two projects with atoms of the same IDs, which differ in everything else. In
// each, one of the bare words is only the other's.
var (
	projectOne = sourceFiles{
		".atd":                      `{"docs_path": "docs/"}`,
		".gitignore":                "other/\n.atd.workspace\n",
		"docs/domain_zz.atom.md":    atomOf("domain_zz", "DOMAIN", "ARCHITECTURE", "STABLE", refList(), refList("mech_both")),
		"docs/mech_both.atom.md":    atomOf("mech_both", "MECHANIC", "IMPLEMENTATION", "STABLE", refList("domain_zz"), refList()),
		"docs/rule_only_1.atom.md":  atomOf("rule_only_1", "RULE", "ARCHITECTURE", "DRAFT", refList("mech_both"), refList()),
		"docs/rule_no_code.atom.md": atomOf("rule_no_code", "RULE", "ARCHITECTURE", "STABLE", refList(), refList()),
		"src/a.go": "package src\n\n// @spec-link [[mech_both]]\nfunc A() {}\n\n// @spec-link mech_both\nfunc B() {}\n\n" +
			"// @spec-link rule_only_2\nfunc C() {}\n\n// @spec-link [[mech_boths]]\nfunc D() {}\n",
		"src/a_test.go": "package src\n\n// @test-link [[mech_both]]\nfunc TestA() {}\n",
	}
	projectTwo = sourceFiles{
		".atd":                        `{"docs_path": "intent/", "orphan_excluded_types": {"RULE": true}}`,
		".gitignore":                  "other/\n.atd.workspace\n",
		"intent/domain_zz.atom.md":    atomOf("domain_zz", "DOMAIN", "BUSINESS", "DRAFT", refList(), refList()),
		"intent/mech_both.atom.md":    atomOf("mech_both", "RULE", "ARCHITECTURE", "DEPRECATED", refList(), refList("rule_only_2")),
		"intent/rule_only_2.atom.md":  atomOf("rule_only_2", "RULE", "ARCHITECTURE", "STABLE", refList("mech_both", "rule_no_code"), refList()),
		"intent/rule_no_code.atom.md": atomOf("rule_no_code", "RULE", "ARCHITECTURE", "STABLE", refList(), refList()),
		"lib/b.go": "package lib\n\n// @spec-link [[rule_no_code]]\nfunc A() {}\n\n// @spec-link rule_only_1\nfunc B() {}\n\n" +
			"// @spec-link rule_only_2\nfunc C() {}\n",
	}
)

// place writes a project and another one below a new directory, as one of the
// ways a project can stand, and returns the project's directory.
func place(t *testing.T, how string, project, other sourceFiles) string {
	t.Helper()
	root := t.TempDir()
	at, otherAt, listed := "mine", "other", []string{}
	entry := func(name, path string) string { return fmt.Sprintf(`{"name": "%s", "path": "%s"}`, name, path) }
	switch how {
	case "alone":
	case "listed first":
		listed = []string{entry("mine", "mine"), entry("other", "other")}
	case "listed last":
		listed = []string{entry("other", "other"), entry("mine", "mine")}
	case "not listed":
		listed = []string{entry("other", "other")}
	case "not listed, in a listed one":
		at, listed = "other/deep/mine", []string{entry("other", "other")}
	case "at the root":
		at, listed = ".", []string{entry("other", "other")}
	case "at the root, listed":
		at, listed = ".", []string{entry("other", "other"), entry("main", ".")}
	default:
		t.Fatalf("no such place: %s", how)
	}
	project.write(t, filepath.Join(root, at))
	if len(listed) > 0 {
		other.write(t, filepath.Join(root, otherAt))
		writeTestFile(t, root, ".atd.workspace", `{"projects": [`+strings.Join(listed, ", ")+`]}`)
	}
	return filepath.Join(root, at)
}

// notTheSame matches the only parts of an answer that may differ: the name the
// project is listed by, and the commit.
var notTheSame = regexp.MustCompile(`,?\n *"project": "[^"]*"| \([0-9a-f]{7,}\)`)

// @test-link [[specification_atd_atom_reference]]
// @test-link [[mechanic_atd_exploration_graph]]
func TestAProjectAnswersTheSameWhereverItStands(t *testing.T) {
	t.Parallel()
	commands := [][]string{
		{"stats"}, {"check", "--full"}, {"check", "--full", "--strict"}, {"lint"}, {"links"}, {"links", "--problems"}, {"crawl"}, {"crawl", "--gaps"},
		{"query", "-s", "zz"}, {"query", "-f", "id", "-s", "mech_both"}, {"query", "-f", "id", "-s", "mech_nope"},
		{"trace", "mech_both"}, {"trace", "domain_zz"}, {"trace", "rule_no_code"}, {"trace", "rule_mech_both"}, {"trace", "zz_nope"},
		{"check", "--atom", "mech_both"}, {"check", "--atom", "rule_mech_both"}, {"links", "--atom", "mech_both"},
		{"check", "--file", "src/a.go"}, {"check", "--file", "lib/b.go"}, {"links", "src/a.go"}, {"links", "lib/b.go"},
		// Those that follow change files.
		{"links", "--staged"}, {"check"}, {"weave"}, {"weave"},
		{"links", "add", "rule_mech_both", "src/a.go:C"}, {"links", "add", "rule_no_code", "lib/b.go:C"}, {"check"},
	}
	for name, c := range map[string]struct {
		project, other sourceFiles
		tags           string // the bare word that names no atom of the project left out
	}{
		"one": {projectOne, projectTwo, "4 tags in 2 files"}, "two": {projectTwo, projectOne, "2 tags in 1 files"},
	} {
		answers := func(t *testing.T, how string) (answers []string, files map[string]string) {
			dir := place(t, how, c.project, c.other)
			runGit(t, dir, "init", "-q")
			runGit(t, dir, "add", "-A")
			runGit(t, dir, "commit", "-q", "-m", "start")
			for i, args := range commands {
				if strings.Join(args, " ") == "links --staged" {
					for file := range c.project {
						if strings.HasSuffix(file, ".go") {
							writeTestFile(t, dir, file, readTestFile(t, filepath.Join(dir, file))+
								"\n// @spec-link [[mech_both]]\nfunc New() {}\n\n// @spec-link [[domain_zz]]\n\nfunc Wide() {}\n")
						}
					}
					runGit(t, dir, "add", "-A")
				}
				r := atdCmd(t, dir, args...)
				text := fmt.Sprintf("%d %v: status %d\n%s", i, args, r.Code, r.All())
				text = strings.ReplaceAll(text, dir, "<project>")
				if args[0] == "query" || slices.Contains(args, "--gaps") {
					// The atoms come in no order.
					lines := strings.Split(strings.ReplaceAll(text, ",\n", "\n"), "\n")
					slices.Sort(lines)
					text = strings.Join(lines, "\n")
				}
				answers = append(answers, notTheSame.ReplaceAllString(text, ""))
			}
			files = map[string]string{}
			for file := range c.project {
				files[file] = readTestFile(t, filepath.Join(dir, file))
			}
			return answers, files
		}

		want, wantFiles := answers(t, "alone")
		for _, sure := range []string{"Summary: 4 atoms", c.tags} {
			if !slices.ContainsFunc(want, func(a string) bool { return strings.Contains(a, sure) }) {
				t.Errorf("project %s, alone, never says %q", name, sure)
			}
		}
		for _, how := range []string{"listed first", "listed last", "not listed", "not listed, in a listed one", "at the root", "at the root, listed"} {
			t.Run(name+" "+how, func(t *testing.T) {
				t.Parallel()
				got, files := answers(t, how)
				for i := range want {
					if got[i] != want[i] {
						t.Errorf("%s\nalone:\n%s", got[i], want[i])
					}
				}
				if !maps.Equal(files, wantFiles) {
					t.Errorf("files after the commands that write: %v\nalone: %v", files, wantFiles)
				}
			})
		}
	}
}

// taggedWith is a source file with one declaration for each tag.
func taggedWith(refs ...string) string {
	src := "package src\n"
	for i, ref := range refs {
		src += fmt.Sprintf("\n// @spec-link [[%s]]\nfunc F%d() {}\n", ref, i)
	}
	return src
}

// The project mine names atoms of the listed lib, of the listed but absent away,
// and of zz, which is not listed.
//
// @test-link [[specification_atd_atom_reference]]
// @test-link [[rule_atd_unknown_atom_tags_are_reported]]
func TestAReferenceToAnotherProject(t *testing.T) {
	t.Parallel()
	setUp := func(t *testing.T, mine string) string {
		root := t.TempDir()
		writeTestFile(t, root, ".atd.workspace", `{"projects": [`+mine+`{"name": "lib", "path": "lib"}, {"name": "away", "path": "away"}]}`)
		projectOne.write(t, filepath.Join(root, "mine"))
		projectTwo.write(t, filepath.Join(root, "lib"))
		return filepath.Join(root, "mine")
	}
	for how, entry := range map[string]string{"listed": `{"name": "mine", "path": "mine"}, `, "not listed": ""} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			dir := setUp(t, entry)
			writeTestFile(t, dir, "src/a.go", taggedWith("mech_both", "lib:mech_both", "lib:rule_only_2", "away:mech_both"))
			runGit(t, dir, "init", "-q")
			runGit(t, dir, "add", "-A")

			wantLine(t, atdOK(t, dir, "check", "--atom", "lib:mech_both"), "lib:mech_both", "1", "0", "DEPRECATED")
			wantLine(t, atdOK(t, dir, "check", "--atom", "mech_both"), "mech_both", "1", "1", "OK")
			wantExit(t, atdCmd(t, dir, "links", "--staged"), 0)
			wantExit(t, atdCmd(t, dir, "lint"), 0, "1 tags name an atom of another project (project:id); not checked, project 'away' is not on this machine")
			wantLine(t, atdOK(t, dir, "links"), "1 naming an atom of another project (project:id): not checked, project 'away' is not on this machine")
			wantExit(t, atdCmd(t, dir, "trace", "away:mech_both"), 1, "'away:mech_both' not checked: project 'away' is not on this machine")

			writeTestFile(t, dir, "src/a.go", taggedWith("rule_only_2", "zz:mech_both", "lib:rule_only_1", "lib:rule_mech_both"))
			runGit(t, dir, "add", "-A")
			for _, args := range [][]string{{"links", "--staged"}, {"links", "--problems"}} {
				wantExit(t, atdCmd(t, dir, args...), 2,
					"[[rule_only_2]]: no atom has this id (did you mean [[lib:rule_only_2]]?)",
					"[[zz:mech_both]]: the workspace lists no project 'zz'",
					"[[lib:rule_only_1]]: no atom has this id (did you mean [[rule_only_1]]?)",
					"[[lib:rule_mech_both]]: no atom has this id (did you mean [[lib:mech_both]]?)")
			}

			before := readTestFile(t, filepath.Join(dir, "src/a.go"))
			for id, why := range map[string]string{
				"rule_only_2": "did you mean 'lib:rule_only_2'?", "away:mech_both": "not on this machine", "zz:mech_both": "no project 'zz'",
			} {
				wantExit(t, atdCmd(t, dir, "links", "add", id, "src/a.go:F0"), 1, "no tag written", why)
			}
			if readTestFile(t, filepath.Join(dir, "src/a.go")) != before {
				t.Error("a refused tag was written")
			}
			atdOK(t, dir, "links", "add", "lib:rule_rule_only_2", "src/a.go:F0")
			if got := readTestFile(t, filepath.Join(dir, "src/a.go")); !strings.Contains(got, "// @spec-link [[lib:rule_only_2]]\nfunc F0()") {
				t.Errorf("links add wrote:\n%s", got)
			}
		})
	}
}

// @test-link [[specification_atd_atom_reference]]
func TestAReferenceInAnAtom(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeTestFile(t, root, ".atd.workspace", `{"projects": [{"name": "mine", "path": "mine"}, {"name": "lib", "path": "lib"}, {"name": "away", "path": "away"}]}`)
	mine := filepath.Join(root, "mine")
	projectOne.write(t, mine)
	projectTwo.write(t, filepath.Join(root, "lib"))
	writeTestFile(t, mine, "src/a.go", "package src\n")
	lint := func(t *testing.T, dir string, code int, texts ...string) string {
		r := atdCmd(t, dir, "lint")
		wantExit(t, r, code, texts...)
		return r.All()
	}

	writeTestFile(t, mine, "docs/rule_only_1.atom.md", atomOf("rule_only_1", "RULE", "ARCHITECTURE", "DRAFT",
		refList("lib:rule_only_2", "away:x", "mine:mech_both"), refList("away:y")))
	lint(t, mine, 0, "2 links between atoms name an atom of another project (project:id); not checked, project 'away' is not on this machine")

	writeTestFile(t, mine, "docs/rule_only_1.atom.md", atomOf("rule_only_1", "RULE", "ARCHITECTURE", "DRAFT",
		refList("rule_only_2", "zz:x", "rule_mech_both"), refList()))
	lint(t, mine, 1,
		"Unresolved parent link: [[rule_only_2]] (did you mean [[lib:rule_only_2]]?)",
		"Unresolved parent link (unknown project): [[zz:x]]",
		"Unresolved parent link: [[rule_mech_both]] (did you mean [[mech_both]]?)")

	// Without a workspace no reference to another project is checked.
	alone := t.TempDir()
	projectOne.write(t, alone)
	writeTestFile(t, alone, "src/a.go", taggedWith("rule_mech_both", "lib:rule_only_2"))
	writeTestFile(t, alone, "docs/rule_only_1.atom.md", atomOf("rule_only_1", "RULE", "ARCHITECTURE", "DRAFT",
		refList("lib:rule_only_2", "rule_mech_both"), refList()))
	lint(t, alone, 1,
		"[[rule_mech_both]]: no atom has this id (did you mean [[mech_both]]?)",
		"Unresolved parent link: [[rule_mech_both]] (did you mean [[mech_both]]?)",
		"1 tags name an atom of another project (project:id); not checked, no workspace is loaded",
		"1 links between atoms name an atom of another project (project:id); not checked, no workspace is loaded")
}

// The project at the root answers to shared, to parent and to its own name, for
// the same atoms.
//
// @test-link [[specification_atd_atom_reference]]
func TestTheNamesOfTheRootsProject(t *testing.T) {
	t.Parallel()
	for how, c := range map[string]struct {
		entry string
		names []string
	}{
		"not listed": {"", []string{"shared", "parent"}},
		"listed":     {`{"name": "main", "path": "."}, `, []string{"main", "shared", "parent"}},
	} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			writeTestFile(t, root, ".atd.workspace", `{"projects": [`+c.entry+`{"name": "lib", "path": "other"}]}`)
			projectOne.write(t, root)
			lib := filepath.Join(root, "other")
			projectTwo.write(t, lib)
			var refs []string
			for _, name := range c.names {
				refs = append(refs, name+":mech_both")
			}
			writeTestFile(t, lib, "lib/b.go", taggedWith(append(refs, "mech_both")...))
			writeTestFile(t, root, "src/a.go", taggedWith(append(refs, "mech_both")...))

			for _, ref := range refs {
				wantLine(t, atdOK(t, lib, "links", "--atom", ref), fmt.Sprintf("[[%s]]: %d tags", refs[0], len(refs)))
				wantLine(t, atdOK(t, root, "links", "--atom", ref), fmt.Sprintf("[[mech_both]]: %d tags", len(refs)+2))
			}
			wantLine(t, atdOK(t, lib, "check", "--atom", "mech_both"), "mech_both", "1", "0", "DEPRECATED")
		})
	}
}

// In a worktree of a listed project, the project's name means the listed
// checkout, and nothing means the worktree.
//
// @test-link [[specification_atd_atom_reference]]
func TestAWorktreeIsNotTheListedProject(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeTestFile(t, root, ".atd.workspace", `{"projects": [{"name": "app", "path": "app"}]}`)
	projectOne.write(t, filepath.Join(root, "app"))
	worktree := filepath.Join(root, "app-w")
	projectOne.write(t, worktree)
	writeTestFile(t, worktree, "docs/rule_new.atom.md", atomOf("rule_new", "RULE", "ARCHITECTURE", "DRAFT", refList(), refList()))
	writeTestFile(t, worktree, "docs/mech_both.atom.md", atomOf("mech_both", "MECHANIC", "IMPLEMENTATION", "DRAFT", refList(), refList()))
	writeTestFile(t, worktree, "src/a.go", taggedWith("app:mech_both", "rule_new", "app:rule_new"))

	wantExit(t, atdCmd(t, worktree, "links", "--problems"), 2, "unknown-atom (1)", "[[app:rule_new]]: no atom has this id (did you mean [[rule_new]]?)")
	var snap struct {
		Context map[string]struct {
			File string `json:"file_path"`
		} `json:"context"`
	}
	for _, id := range []string{"mech_both", "app:mech_both"} {
		decodeJSON(t, atdOK(t, worktree, "trace", id), &snap)
	}
	if own, listed := snap.Context["mech_both"].File, snap.Context["app:mech_both"].File; own != filepath.Join(worktree, "docs/mech_both.atom.md") ||
		listed != filepath.Join(root, "app/docs/mech_both.atom.md") {
		t.Errorf("mech_both is %s, app:mech_both is %s", own, listed)
	}
	writeTestFile(t, root, "app/src/b.go", taggedWith("rule_new"))
	r := atdCmd(t, filepath.Join(root, "app"), "links", "--problems", "src/b.go")
	if wantExit(t, r, 2, "[[rule_new]]: no atom has this id"); strings.Contains(r.All(), "did you mean") {
		t.Errorf("the worktree is suggested:\n%s", r.All())
	}
}

// A file of a project inside this one is not a change to this one's atoms.
//
// @test-link [[specification_atd_check_scope]]
func TestCheckPassesOverTheFilesOfAProjectInside(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	projectOne.write(t, root)
	projectTwo.write(t, filepath.Join(root, "inner"))
	runGit(t, root, "init", "-q")
	runGit(t, root, "add", "-A")
	runGit(t, root, "commit", "-q", "-m", "start")
	editTestFile(t, root, "inner/intent/mech_both.atom.md", "Why.", "Because.")
	editTestFile(t, root, "inner/lib/b.go", "// @spec-link [[rule_no_code]]\n", "")

	r := atdCmd(t, root, "check")
	wantExit(t, r, 3, "0 source, 0 test, 0 atom, 2 other files; 0 atoms in scope")
	editTestFile(t, root, "docs/rule_no_code.atom.md", "Why.", "Because.")
	rows := parseCheckReport(t, atdOK(t, root, "check"))
	if len(rows) != 1 || rows[0].AtomID != "rule_no_code" {
		t.Errorf("in scope: %+v", rows)
	}
	wantLine(t, atdOK(t, filepath.Join(root, "inner"), "check"), "1 source, 0 test, 1 atom, 0 other files; 2 atoms in scope")
}
