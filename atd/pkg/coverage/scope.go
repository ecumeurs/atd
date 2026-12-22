package coverage

import (
	"bytes"
	"fmt"
	"os/exec"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// LineRange is an inclusive range of lines in the new version of a file.
type LineRange struct{ From, To int }

// ChangedFile is one file a change touched, with the lines it touched.
type ChangedFile struct {
	Path    string // project-relative slash path
	Deleted bool
	// Whole is true when every line counts as changed: a new or untracked
	// file, or a change git reports without line detail (a binary file).
	Whole bool
	Lines []LineRange
	// seams are the entries of Lines where the change only deleted: the lines
	// on either side, which it touched but did not write.
	seams []LineRange
	// Unedited is true when the file was only renamed or changed mode: its
	// declarations are in scope, but the change wrote none of its lines.
	Unedited bool
	// New is true when the file did not exist before the change.
	New bool
	// OldPath is the file's path before the change when it was renamed.
	OldPath string
}

// Touches reports whether the change touched any line in [from, to].
func (f ChangedFile) Touches(from, to int) bool {
	if f.Whole {
		return true
	}
	for _, r := range f.Lines {
		if r.From <= to && from <= r.To {
			return true
		}
	}
	return false
}

// Adds reports whether the change wrote the given line.
func (f ChangedFile) Adds(line int) bool {
	if f.Whole {
		return !f.Unedited
	}
	for _, r := range f.Lines {
		if r.From <= line && line <= r.To && !slices.Contains(f.seams, r) {
			return true
		}
	}
	return false
}

// Scope is the set of files a check looks at, and where it came from.
type Scope struct {
	// Label describes the scope for people: "changes since HEAD~2
	// (merge-base 1a2b3c4)", "staged changes", "git diff main...HEAD".
	Label string
	Files []ChangedFile
	// How many of the files are changed in commits since the base, staged,
	// modified but unstaged, and untracked. A file can count in several.
	Committed, Staged, Unstaged, Untracked int
	// Detailed is false for legacy scopes where the four counts are not
	// known (raw git diff arguments).
	Detailed bool
	// OldRef is the commit that holds the state before the change, used to
	// find the links the change removed. Empty when it cannot be told.
	OldRef string
}

func (s *Scope) byPath() map[string]ChangedFile {
	m := make(map[string]ChangedFile, len(s.Files))
	for _, f := range s.Files {
		m[f.Path] = f
	}
	return m
}

// Describe renders the first lines of a report: what was looked at.
func (s *Scope) Describe() string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Scope: %s: %d files", s.Label, len(s.Files)))
	if s.Detailed {
		sb.WriteString(fmt.Sprintf(" (%d committed, %d staged, %d unstaged, %d untracked)", s.Committed, s.Staged, s.Unstaged, s.Untracked))
	}
	return sb.String()
}

func git(root string, args ...string) (string, error) {
	full := append([]string{"-C", root, "-c", "core.quotepath=off"}, args...)
	cmd := exec.Command("git", full...)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(errb.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), firstLineOf(msg))
	}
	return out.String(), nil
}

func firstLineOf(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

func nameList(out string) []string {
	var names []string
	for _, l := range strings.Split(out, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			names = append(names, l)
		}
	}
	return names
}

// SinceScope is everything that differs from base: the commits made since
// it, what is staged, what is modified and not staged, and untracked files.
// The comparison starts at the merge-base of base and HEAD, so work that
// landed on base itself in the meantime does not count as changed here.
//
// @spec-link [[specification_atd_check_scope]]
func SinceScope(root, base string) (*Scope, error) {
	if _, err := git(root, "rev-parse", "--is-inside-work-tree"); err != nil {
		return nil, fmt.Errorf("not a git repository: a change scope needs git (use --full, --atom or --file instead)")
	}
	if _, err := git(root, "rev-parse", "--verify", "--quiet", base+"^{commit}"); err != nil {
		return nil, fmt.Errorf("unknown base %q: not a commit, branch or tag of this repository", base)
	}
	start := base
	label := "changes since " + base
	if mb, err := git(root, "merge-base", base, "HEAD"); err == nil {
		start = strings.TrimSpace(mb)
		if short, err := git(root, "rev-parse", "--short", start); err == nil {
			label += " (" + strings.TrimSpace(short) + ")"
		}
	}
	patch, err := git(root, "diff", "--relative", "--no-color", "--no-ext-diff", "-M", "-U0", start)
	if err != nil {
		return nil, err
	}
	s := &Scope{Label: label, Detailed: true, Files: parsePatch(patch), OldRef: start}
	seen := s.byPath()

	untracked, err := git(root, "ls-files", "--others", "--exclude-standard")
	if err != nil {
		return nil, err
	}
	for _, p := range nameList(untracked) {
		s.Untracked++
		if _, ok := seen[p]; !ok {
			s.Files = append(s.Files, ChangedFile{Path: p, Whole: true, New: true})
		}
	}
	if out, err := git(root, "diff", "--relative", "--name-only", start, "HEAD"); err == nil {
		s.Committed = len(nameList(out))
	}
	if out, err := git(root, "diff", "--relative", "--name-only", "--cached"); err == nil {
		s.Staged = len(nameList(out))
	}
	if out, err := git(root, "diff", "--relative", "--name-only"); err == nil {
		s.Unstaged = len(nameList(out))
	}
	sort.Slice(s.Files, func(i, j int) bool { return s.Files[i].Path < s.Files[j].Path })
	return s, nil
}

// StagedScope is what the next commit would record.
func StagedScope(root string) (*Scope, error) {
	patch, err := git(root, "diff", "--relative", "--cached", "--no-color", "--no-ext-diff", "-M", "-U0")
	if err != nil {
		return nil, err
	}
	s := &Scope{Label: "staged changes", Files: parsePatch(patch), OldRef: "HEAD"}
	return s, nil
}

// DiffArgsScope is the files `git diff <args>` reports: the older way to
// name a scope ("main...HEAD"), kept for the scripts that use it.
func DiffArgsScope(root string, args []string) (*Scope, error) {
	full := append([]string{"diff", "--relative", "--no-color", "--no-ext-diff", "-M", "-U0"}, args...)
	patch, err := git(root, full...)
	if err != nil {
		return nil, err
	}
	return &Scope{Label: "git diff " + strings.Join(args, " "), Files: parsePatch(patch), OldRef: diffOldRef(root, args)}, nil
}

// diffOldRef works out which commit is the "before" side of `git diff
// <args>` for the argument forms in use: none or --cached (HEAD), "A",
// "A B", "A..B" (A), and "A...B" (the merge-base). Anything else gives "".
func diffOldRef(root string, args []string) string {
	var revs []string
	for _, a := range args {
		if a == "--" {
			break
		}
		if a == "--cached" || a == "--staged" {
			continue
		}
		if strings.HasPrefix(a, "-") {
			return ""
		}
		revs = append(revs, a)
	}
	ref := "HEAD"
	switch {
	case len(revs) == 0:
	case len(revs) > 2:
		return ""
	case strings.Contains(revs[0], "..."):
		a, b, _ := strings.Cut(revs[0], "...")
		if b == "" {
			b = "HEAD"
		}
		mb, err := git(root, "merge-base", a, b)
		if err != nil {
			return ""
		}
		ref = strings.TrimSpace(mb)
	case strings.Contains(revs[0], ".."):
		ref, _, _ = strings.Cut(revs[0], "..")
	default:
		ref = revs[0]
	}
	if _, err := git(root, "rev-parse", "--verify", "--quiet", ref+"^{commit}"); err != nil {
		return ""
	}
	return ref
}

var hunkRegex = regexp.MustCompile(`^@@ -\d+(?:,\d+)? \+(\d+)(?:,(\d+))? @@`)

// parsePatch reads `git diff -U0` output into files and changed lines.
func parsePatch(patch string) []ChangedFile {
	var files []ChangedFile
	var cur *ChangedFile
	binary := false
	flush := func() {
		if cur != nil && cur.Path != "" {
			if !cur.Deleted && len(cur.Lines) == 0 {
				cur.Whole = true // mode change, rename without edits, binary
				cur.Unedited = !cur.New && !binary
			}
			files = append(files, *cur)
		}
		cur = nil
		binary = false
	}
	for _, l := range strings.Split(patch, "\n") {
		switch {
		case strings.HasPrefix(l, "diff --git "):
			flush()
			cur = &ChangedFile{}
			// "diff --git a/x b/x": the path is settled by the lines below
			// when they exist; this is the fallback for a binary file.
			if i := strings.LastIndex(l, " b/"); i >= 0 {
				cur.Path = l[i+3:]
			}
		case cur == nil:
		case strings.HasPrefix(l, "Binary files "):
			binary = true
		case strings.HasPrefix(l, "deleted file mode"):
			cur.Deleted = true
		case strings.HasPrefix(l, "new file mode"):
			cur.Whole = true
			cur.New = true
		case strings.HasPrefix(l, "rename from "):
			cur.OldPath = strings.TrimPrefix(l, "rename from ")
		case strings.HasPrefix(l, "rename to "):
			cur.Path = strings.TrimPrefix(l, "rename to ")
		case strings.HasPrefix(l, "+++ b/"):
			cur.Path = strings.TrimRight(strings.TrimPrefix(l, "+++ b/"), "\t")
		case strings.HasPrefix(l, "--- a/") && cur.Deleted:
			cur.Path = strings.TrimRight(strings.TrimPrefix(l, "--- a/"), "\t")
		case strings.HasPrefix(l, "@@ "):
			m := hunkRegex.FindStringSubmatch(l)
			if m == nil {
				continue
			}
			from, _ := strconv.Atoi(m[1])
			n := 1
			if m[2] != "" {
				n, _ = strconv.Atoi(m[2])
			}
			if n == 0 { // lines were only removed here: the seam is what changed
				if from < 1 {
					from = 1
				}
				seam := LineRange{from, from + 1}
				cur.Lines = append(cur.Lines, seam)
				cur.seams = append(cur.seams, seam)
				continue
			}
			cur.Lines = append(cur.Lines, LineRange{from, from + n - 1})
		}
	}
	flush()
	return files
}

// gitBytes runs git and returns its raw output, for file contents.
func gitBytes(root string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
