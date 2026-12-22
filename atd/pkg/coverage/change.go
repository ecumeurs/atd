package coverage

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"atd-tools/pkg/exploration"
	"atd-tools/pkg/links"
)

// ProjectRel turns a path given by a person (relative to the working
// directory, "./"-prefixed, or absolute) into a project-relative slash
// path, so that every spelling of a path means the same file.
//
// @spec-link [[rule_atd_paths_any_spelling]]
func ProjectRel(root, p string) (string, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(absRoot); err == nil {
		absRoot = resolved
	}
	try := func(abs string) (string, bool) {
		abs = filepath.Clean(abs)
		if resolved, err := filepath.EvalSymlinks(abs); err == nil {
			abs = resolved
		}
		rel, err := filepath.Rel(absRoot, abs)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return "", false
		}
		return filepath.ToSlash(rel), true
	}
	if filepath.IsAbs(p) {
		if rel, ok := try(p); ok {
			return rel, nil
		}
		return "", fmt.Errorf("%s is outside the project (%s)", p, absRoot)
	}
	// A relative path is read from the working directory first, as a shell
	// would; when that names nothing, from the project root, which is how
	// atd prints paths.
	if cwd, err := os.Getwd(); err == nil {
		if rel, ok := try(filepath.Join(cwd, p)); ok {
			if _, statErr := os.Stat(filepath.Join(absRoot, rel)); statErr == nil {
				return rel, nil
			}
		}
	}
	if rel, ok := try(filepath.Join(absRoot, p)); ok {
		return rel, nil
	}
	return "", fmt.Errorf("%s is outside the project (%s)", p, absRoot)
}

// changeScope is a Scope resolved against the project: which atoms it
// brings in and why, and what it says about the tags it touched.
type changeScope struct {
	scope   *Scope
	atomIDs []string
	via     map[string][]string
	// touched lists, in order, what the change touched and the atoms each
	// brings in: one entry per changed declaration, file-wide tag or atom
	// file.
	touched []touchedAnchor

	codeFiles, testFiles, atomFiles, otherFiles int
	deletedAtoms                    []string
	// newProblems sit on lines the change added or edited; oldProblems
	// were already in the changed files.
	newProblems []exploration.LinkProblem
	oldProblems int
	// untagged lists changed declarations no tag covers, as "file:line name".
	untagged      []string
	untaggedFiles int
	// elsewhere counts atoms linked from changed files whose own
	// declaration the change did not touch.
	elsewhere int
}

type touchedAnchor struct {
	file, where string
	atoms       []string
}

type linkRef struct {
	atomID string
	tag    links.Tag
}

// resolveScope works out which atoms a change is about: the atom files it
// edited, and the atoms linked from the declarations it touched. A tag that
// is attached to no declaration stands for its whole file, so any change
// to the file brings its atom in.
//
// @spec-link [[specification_atd_check_scope]]
func resolveScope(e *exploration.Explorer, scope *Scope, wholeFiles bool) *changeScope {
	c := &changeScope{scope: scope, via: map[string][]string{}}
	byFile := map[string][]linkRef{}
	for _, sl := range e.SpecLinks {
		byFile[sl.FilePath] = append(byFile[sl.FilePath], linkRef{sl.AtomID, sl.Tag})
	}
	for _, tl := range e.TestLinks {
		byFile[tl.TestFile] = append(byFile[tl.TestFile], linkRef{tl.AtomID, tl.Tag})
	}
	atomByPath := map[string]string{}
	for id, node := range e.Graph.Atoms {
		if node != nil && node.FilePath != "" {
			if rel, err := filepath.Rel(e.ProjectRoot, node.FilePath); err == nil {
				atomByPath[filepath.ToSlash(rel)] = id
			}
		}
	}

	seen := map[string]bool{}
	touchedAt := map[string]int{}
	add := func(id, why string) {
		if !seen[id] {
			seen[id] = true
			c.atomIDs = append(c.atomIDs, id)
		}
		file, where, _ := strings.Cut(why, "\x00")
		why = strings.Replace(why, "\x00", ": ", 1)
		i, ok := touchedAt[why]
		if !ok {
			i = len(c.touched)
			touchedAt[why] = i
			c.touched = append(c.touched, touchedAnchor{file: file, where: where})
		}
		dup := false
		for _, a := range c.touched[i].atoms {
			dup = dup || a == id
		}
		if !dup {
			c.touched[i].atoms = append(c.touched[i].atoms, id)
		}
		for _, v := range c.via[id] {
			if v == why {
				return
			}
		}
		c.via[id] = append(c.via[id], why)
	}
	skipped := map[string]bool{}
	deleted := map[string]bool{}

	for _, f := range scope.Files {
		if strings.HasSuffix(f.Path, ".atom.md") {
			c.atomFiles++
			id := strings.TrimSuffix(filepath.Base(f.Path), ".atom.md")
			if f.Deleted {
				c.deletedAtoms = append(c.deletedAtoms, id)
				deleted[id] = true
				continue
			}
			if known, ok := atomByPath[f.Path]; ok {
				id = known
			}
			add(id, f.Path+"\x00atom edited")
			continue
		}
		switch {
		case !links.Scannable(f.Path):
			c.otherFiles++
		case links.IsTestPath(f.Path):
			c.testFiles++
		default:
			c.codeFiles++
		}
		if f.Deleted {
			continue
		}
		for _, ref := range byFile[f.Path] {
			t := ref.tag
			whole := t.Scope == links.ScopeFile || t.Scope == links.ScopeUnknown
			from, to := t.Line, t.Line
			if !whole {
				from, to = min(t.Line, t.Start), max(t.Line, t.End)
			}
			if !wholeFiles && !whole && !f.Touches(from, to) {
				skipped[ref.atomID] = true
				continue
			}
			where := t.Where()
			if whole {
				where = "(file-wide tags)"
			}
			add(ref.atomID, f.Path+"\x00"+where)
		}
		c.findUntagged(e, f)
	}
	for id := range skipped {
		if !seen[id] {
			c.elsewhere++
		}
	}

	files := scope.byPath()
	for _, p := range e.LinkProblems() {
		f, inScope := files[p.Tag.File]
		switch {
		case p.Code == exploration.ProblemUnknownAtom && deleted[p.Tag.ID]:
			p.Detail = "the atom is deleted by this change"
			c.newProblems = append(c.newProblems, p)
		case !inScope:
		case f.Touches(p.Tag.Line, p.Tag.Line) && p.Code != exploration.ProblemUnsure:
			c.newProblems = append(c.newProblems, p)
		default:
			c.oldProblems++
		}
	}
	sort.Strings(c.deletedAtoms)
	return c
}

// findUntagged records the declarations of a changed file that the change
// touched and that no tag covers, on themselves or on what encloses them.
func (c *changeScope) findUntagged(e *exploration.Explorer, f ChangedFile) {
	if !links.Scannable(f.Path) {
		return
	}
	fs := e.Scans[f.Path]
	if fs == nil {
		info, err := os.Stat(filepath.Join(e.ProjectRoot, f.Path))
		if err != nil || info.Size() > 1<<20 {
			return
		}
		if fs, err = e.ScanOne(f.Path); err != nil {
			return
		}
	}
	tagged := map[int]bool{}
	for _, t := range fs.Tags {
		if t.Decl >= 0 {
			tagged[t.Decl] = true
		}
	}
	n := 0
	for i, d := range fs.Decls {
		if d.Skip || !d.Named || d.Container || d.Kind == "sfc-block" || !f.Touches(d.Start, d.End) {
			continue
		}
		covered := false
		for p := i; p >= 0; p = fs.Decls[p].Parent {
			covered = covered || tagged[p]
		}
		if covered {
			continue
		}
		n++
		c.untagged = append(c.untagged, fmt.Sprintf("%s:%d %s", f.Path, d.Start, d.Name))
	}
	if n > 0 {
		c.untaggedFiles++
	}
}

func (c *changeScope) header() string {
	return fmt.Sprintf("%s\n       %d source, %d test, %d atom, %d other files; %d atoms in scope\n",
		c.scope.Describe(), c.codeFiles, c.testFiles, c.atomFiles, c.otherFiles, len(c.atomIDs))
}

// footer renders what the change says beyond the coverage table.
func (c *changeScope) footer(o Options) string {
	var sb strings.Builder
	if len(c.touched) > 0 {
		sb.WriteString("\nWhat the change touched, and the atoms to re-read for it:\n")
		last := ""
		for _, t := range c.touched {
			if t.where == "atom edited" {
				sb.WriteString(fmt.Sprintf("  %s (atom edited)\n", t.file))
				last = ""
				continue
			}
			if t.file != last {
				sb.WriteString("  " + t.file + "\n")
				last = t.file
			}
			sb.WriteString(fmt.Sprintf("    %s -> %s\n", t.where, strings.Join(t.atoms, ", ")))
		}
	}
	if len(c.newProblems) > 0 {
		sb.WriteString(fmt.Sprintf("\nFAIL: %d link problems introduced by this change:\n", len(c.newProblems)))
		for _, p := range c.newProblems {
			sb.WriteString("  " + p.String() + "\n")
			if p.Code == exploration.ProblemFileWide {
				sb.WriteString(fmt.Sprintf("    put it directly above the declaration it is about; `atd links %s` lists them\n", p.Tag.File))
			}
		}
	}
	if c.oldProblems > 0 {
		sb.WriteString(fmt.Sprintf("\nNote: %d link problems were already in the changed files (atd links --problems <file> lists them).\n", c.oldProblems))
	}
	if len(c.deletedAtoms) > 0 {
		sb.WriteString(fmt.Sprintf("\nDeleted atoms: %s\n", strings.Join(c.deletedAtoms, ", ")))
	}
	if c.elsewhere > 0 {
		sb.WriteString(fmt.Sprintf("\nNot shown: %d atoms linked from the changed files on declarations this change did not touch (--whole-files includes them).\n", c.elsewhere))
	}
	if len(c.untagged) > 0 {
		if o.Untagged {
			sb.WriteString(fmt.Sprintf("\nChanged declarations no tag covers (%d):\n", len(c.untagged)))
			for _, u := range c.untagged {
				sb.WriteString("  " + u + "\n")
			}
		} else {
			sb.WriteString(fmt.Sprintf("\nChanged declarations no tag covers: %d in %d files (--untagged lists them).\n", len(c.untagged), c.untaggedFiles))
		}
	}
	return sb.String()
}
