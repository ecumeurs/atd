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
	// removed lists the links the change took away: a deleted tag, a
	// deleted declaration that carried one, or a deleted file.
	removed []removedLink
	// removedUnknown is true when the state before the change could not
	// be read, so removed links were not looked for.
	removedUnknown bool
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

// removedLink is one link that existed before the change and does not
// after it.
type removedLink struct {
	file, kind, atomID, where string
	fileDeleted               bool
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
		if !e.Owns(f.Path) {
			c.otherFiles++
			continue
		}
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
		c.findRemoved(e, f, byFile[f.Path], deleted, add)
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
		case scope.AddsProblem(e, f, p):
			c.newProblems = append(c.newProblems, p)
		default:
			c.oldProblems++
		}
	}
	sort.Strings(c.deletedAtoms)
	return c
}

// AddsProblem reports whether the change is what made p a problem: it wrote
// the tag, or it deleted lines beside a tag that was on a declaration before.
//
// @spec-link [[rule_atd_new_link_problems_fail]]
func (s *Scope) AddsProblem(e *exploration.Explorer, f ChangedFile, p exploration.LinkProblem) bool {
	if f.Deleted || p.Code == exploration.ProblemUnsure {
		return false
	}
	if f.Adds(p.Tag.Line) {
		return true
	}
	if p.Code != exploration.ProblemFileWide || f.Whole || !f.Touches(p.Tag.Line, p.Tag.Line) || s.OldRef == "" {
		return false
	}
	oldPath := f.Path
	if f.OldPath != "" {
		oldPath = f.OldPath
	}
	before, err := gitBytes(e.ProjectRoot, "show", s.OldRef+":./"+oldPath)
	if err != nil {
		return false
	}
	var patterns []string
	if e.Config != nil {
		patterns = e.Config.E2EPaths
	}
	for _, t := range links.ScanFile(oldPath, before, links.Options{E2EPatterns: patterns}).Tags {
		if t.Kind == p.Tag.Kind && t.ID == p.Tag.ID && t.Scope == links.ScopeFile {
			return false
		}
	}
	return true
}

// findRemoved compares the tags a file held before the change with the
// ones it holds now. An atom that the file linked more often before than
// now has lost a link: its tag was deleted, the declaration carrying it
// was deleted, or the whole file was. Such an atom is in scope, because
// the change may have taken away its only implementation or test.
// Renaming a declaration or moving a tag within the file removes nothing.
//
// @spec-link [[rule_atd_removed_links_are_in_scope]]
func (c *changeScope) findRemoved(e *exploration.Explorer, f ChangedFile, now []linkRef, deletedAtoms map[string]bool, add func(id, why string)) {
	if f.New || !links.Scannable(f.Path) {
		return
	}
	if c.scope.OldRef == "" {
		c.removedUnknown = true
		return
	}
	oldPath := f.Path
	if f.OldPath != "" {
		oldPath = f.OldPath
	}
	if outsideScan(oldPath) {
		return
	}
	before, err := gitBytes(e.ProjectRoot, "show", c.scope.OldRef+":./"+oldPath)
	if err != nil || !links.HasTags(before) || len(before) > 4<<20 {
		return // the file did not exist at the base, or held no tag
	}
	var patterns []string
	if e.Config != nil {
		patterns = e.Config.E2EPaths
	}
	if !f.Deleted && e.Scans[f.Path] == nil {
		// The project scan holds no tag for this file. Either the tags
		// are gone, or the file is one the scan leaves out (ignored,
		// too large): then it carried no link before either.
		if fs, err := e.ScanOne(f.Path); err != nil || len(fs.Tags) > 0 {
			return
		}
	}
	type key struct{ kind, id string }
	count := map[key]int{}
	names := map[key]map[string]bool{}
	for _, ref := range now {
		if f.Deleted {
			break
		}
		k := key{ref.tag.Kind, ref.atomID}
		count[k]++
		if names[k] == nil {
			names[k] = map[string]bool{}
		}
		names[k][ref.tag.Where()] = true
	}
	old := links.ScanFile(oldPath, before, links.Options{E2EPatterns: patterns})
	was := map[key][]string{}
	var order []key
	for _, t := range old.Tags {
		id, ok := e.ResolveTagID(t.ID)
		if !ok || deletedAtoms[id] {
			continue // named no atom, or its atom is deleted by this change
		}
		k := key{t.Kind, id}
		if _, seen := was[k]; !seen {
			order = append(order, k)
		}
		was[k] = append(was[k], t.Where())
	}
	for _, k := range order {
		if len(was[k]) <= count[k] {
			continue
		}
		// Name the places that no longer carry the link.
		var gone []string
		for _, w := range was[k] {
			if !names[k][w] {
				gone = append(gone, w)
			}
		}
		if len(gone) == 0 {
			gone = was[k][:len(was[k])-count[k]]
		}
		where := "on " + strings.Join(dedup(gone), ", ")
		if where == "on FILE-WIDE" {
			where = "a file-wide tag"
		}
		c.removed = append(c.removed, removedLink{file: f.Path, kind: k.kind, atomID: k.id, where: where, fileDeleted: f.Deleted})
		what := "link removed"
		if f.Deleted {
			what = "file deleted"
		}
		add(k.id, fmt.Sprintf("%s\x00%s: @%s-link was %s", f.Path, what, k.kind, where))
	}
}

func dedup(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// outsideScan reports whether a path is in a directory the project scan
// never reads, so that a file deleted there is not taken for a lost link.
func outsideScan(rel string) bool {
	segs := strings.Split(rel, "/")
	for _, s := range segs[:len(segs)-1] {
		if strings.HasPrefix(s, ".") || s == "vendor" || s == "node_modules" || s == "dist" || s == "build" {
			return true
		}
	}
	return false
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
		// Data members are not listed: a rule is carried by the type or
		// by the functions that use the field.
		if d.Skip || !d.Named || d.Container || d.Kind == "sfc-block" || d.Kind == "field" || !f.Touches(d.Start, d.End) {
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
	if len(c.removed) > 0 {
		sb.WriteString(fmt.Sprintf("\nLinks removed by this change (%d); the atoms are in the table above with what they have left:\n", len(c.removed)))
		for _, r := range c.removed {
			how := "tag or declaration deleted"
			if r.fileDeleted {
				how = "file deleted"
			}
			sb.WriteString(fmt.Sprintf("  %s: @%s-link [[%s]] was %s (%s)\n", r.file, r.kind, r.atomID, r.where, how))
		}
	}
	if c.removedUnknown {
		sb.WriteString("\nNote: removed links were not looked for: the commit this diff starts from could not be determined (use --since <base>).\n")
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
