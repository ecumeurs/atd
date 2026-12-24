package workspace

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// AtomSuffix ends the name of every atom file.
const AtomSuffix = ".atom.md"

// AtomFile is one atom file. Two files of a project may carry the same ID.
type AtomFile struct {
	ID   string // the file's name, without its suffix
	Path string // absolute
}

// Files lists the project's files by their slash-separated paths from its root,
// each directory's entries in the order of their names.
// @spec-link [[rule_atd_file_has_one_project]]
func (p *Project) Files() ([]string, error) { return p.FilesUnder(p.Root) }

// Owns reports whether a file, on disk or not, named by its slash-separated path
// from the root belongs to the project rather than to one inside it.
// @spec-link [[rule_atd_file_has_one_project]]
func (p *Project) Owns(rel string) bool { return !p.borders(p.Root).crossed(path.Dir(rel)) }

// Atoms lists the project's atom files, reading its docs path alone.
// @spec-link [[rule_atd_atoms_are_those_under_docs_path]]
func (p *Project) Atoms() ([]AtomFile, error) {
	if p.DocsDir == p.Settings.DocsLocation() && p.docsAreAnothers() {
		return nil, nil
	}
	files, err := p.FilesUnder(p.DocsDir)
	if err != nil {
		return nil, err
	}
	var atoms []AtomFile
	for _, rel := range files {
		if id, isAtom := strings.CutSuffix(path.Base(rel), AtomSuffix); isAtom {
			atoms = append(atoms, AtomFile{ID: id, Path: filepath.Join(p.DocsDir, rel)})
		}
	}
	return atoms, nil
}

// docsAreAnothers reports whether a directory from the root down to the docs
// path is itself a project.
func (p *Project) docsAreAnothers() bool {
	rel, below := relative(p.Root, p.DocsDir)
	return below && p.borders(p.Root).crossed(rel)
}

// FilesUnder lists the files of one directory as Files does, by their paths from
// it. It is empty when the directory is not there.
// @spec-link [[module_atd_projects]]
func (p *Project) FilesUnder(dir string) ([]string, error) {
	if !isDir(dir) {
		return nil, nil
	}
	prefix, below := relative(p.Root, dir)
	if !below {
		prefix = "."
	}
	patterns := p.Settings.GitignorePatterns
	found, err := gitFiles(dir)
	if errors.Is(err, errNoRepository) {
		patterns = p.walkPatterns()
		found = walkedFiles(dir)
	} else if err != nil {
		return nil, err
	}

	borders := p.borders(dir)
	found = slices.DeleteFunc(found, func(rel string) bool {
		return borders.crossed(path.Dir(rel)) || matchesAny(patterns, path.Join(prefix, rel))
	})
	slices.SortFunc(found, inWalkOrder)
	return slices.Compact(found), nil
}

// relative is the slash-separated path from root to dir, when dir is at root or
// below it.
func relative(root, dir string) (string, bool) {
	rel, err := filepath.Rel(root, dir)
	if err != nil || !filepath.IsLocal(rel) {
		return "", false
	}
	return filepath.ToSlash(rel), true
}

// inWalkOrder orders paths as a walk of their tree meets them: "a/x" comes
// before "a-b/x".
func inWalkOrder(a, b string) int {
	for i := 0; i < len(a) && i < len(b); i++ {
		switch {
		case a[i] == b[i]:
		case a[i] == '/':
			return -1
		case b[i] == '/':
			return 1
		default:
			return int(a[i]) - int(b[i])
		}
	}
	return len(a) - len(b)
}

// borders tells which directories below a start belong to other projects.
type borders struct {
	start  string
	listed map[string]bool
	known  map[string]bool
}

func (p *Project) borders(start string) *borders {
	b := &borders{start: start, listed: map[string]bool{}, known: map[string]bool{".": false}}
	if p.Workspace != nil {
		for _, e := range p.Workspace.Projects {
			b.listed[p.Workspace.Dir(e)] = true
		}
	}
	return b
}

// crossed reports whether dir, a path from the start, or a directory between
// the two is the root of a project.
func (b *borders) crossed(dir string) bool {
	if known, ok := b.known[dir]; ok {
		return known
	}
	abs := filepath.Join(b.start, dir)
	other := b.crossed(path.Dir(dir)) || b.listed[abs] || hasConfig(abs)
	b.known[dir] = other
	return other
}

var errNoRepository = errors.New("not in a git repository")

// gitVariables are those that tie git to one repository, as `git rev-parse
// --local-env-vars` lists them. A hook sets them for the project committed.
var gitVariables = []string{
	"GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_CONFIG", "GIT_CONFIG_PARAMETERS",
	"GIT_CONFIG_COUNT", "GIT_OBJECT_DIRECTORY", "GIT_DIR", "GIT_WORK_TREE",
	"GIT_IMPLICIT_WORK_TREE", "GIT_GRAFT_FILE", "GIT_INDEX_FILE",
	"GIT_NO_REPLACE_OBJECTS", "GIT_REPLACE_REF_BASE", "GIT_PREFIX",
	"GIT_SHALLOW_FILE", "GIT_COMMON_DIR",
}

// gitFiles lists the files on disk under dir that git tracks or would track.
func gitFiles(dir string) ([]string, error) {
	cmd := exec.Command("git", "-C", dir, "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	cmd.Env = append(slices.DeleteFunc(os.Environ(), func(kv string) bool {
		name, _, _ := strings.Cut(kv, "=")
		return slices.Contains(gitVariables, name)
	}), "LC_ALL=C")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	switch {
	case err == nil:
	case errors.Is(err, exec.ErrNotFound), strings.Contains(stderr.String(), "not a git repository"):
		return nil, errNoRepository
	default:
		return nil, fmt.Errorf("git cannot list the files of %s: %w: %s", dir, err, strings.TrimSpace(stderr.String()))
	}
	// A deleted file is still in the index, and a repository inside this one is
	// listed as a directory.
	return slices.DeleteFunc(strings.Split(string(out), "\x00"), func(rel string) bool {
		if rel == "" {
			return true
		}
		info, err := os.Lstat(filepath.Join(dir, rel))
		return err != nil || info.IsDir()
	}), nil
}

// walkedFiles lists the files under dir where there is no git to ask.
func walkedFiles(dir string) []string {
	var files []string
	// A directory that can't be read is passed over, so the walk never fails.
	_ = fs.WalkDir(os.DirFS(dir), ".", func(rel string, entry fs.DirEntry, err error) error {
		switch {
		case err != nil || rel == ".":
		case entry.IsDir() && neverWalked(entry.Name()):
			return fs.SkipDir
		case !entry.IsDir() && !passedOver(rel):
			files = append(files, rel)
		}
		return nil
	})
	return files
}

func neverWalked(dirName string) bool {
	return strings.HasPrefix(dirName, ".") || slices.Contains([]string{"vendor", "node_modules", "dist", "build"}, dirName)
}

func passedOver(rel string) bool {
	return strings.HasPrefix(rel, ".") ||
		strings.Contains(rel, "/.") ||
		strings.Contains(rel, "vendor/") ||
		strings.Contains(rel, "node_modules/") ||
		strings.Contains(rel, "dist/") ||
		strings.Contains(rel, "build/")
}

// walkPatterns are the patterns left out of a walk: the project's own, or the
// usual build directories, and the plain lines of the .gitignore at its root.
func (p *Project) walkPatterns() []string {
	patterns := slices.Clone(p.Settings.GitignorePatterns)
	if patterns == nil {
		patterns = []string{"node_modules/", ".git/", "dist/", "build/", "target/", ".vscode/"}
	}
	data, err := os.ReadFile(filepath.Join(p.Root, ".gitignore"))
	if err != nil {
		return patterns
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "#") && !strings.HasPrefix(line, "!") {
			patterns = append(patterns, line)
		}
	}
	return patterns
}

func matchesAny(patterns []string, rel string) bool {
	return slices.ContainsFunc(patterns, func(pattern string) bool { return matches(pattern, rel) })
}

// matches reports whether a pattern written as in .gitignore names a path from
// the project's root or, unless it starts with a slash, any part of it.
func matches(pattern, rel string) bool {
	pattern = strings.TrimSpace(pattern)
	anchored := strings.HasPrefix(pattern, "/")
	pattern = strings.TrimSuffix(strings.TrimPrefix(pattern, "/"), "/")
	if pattern == "" {
		return false
	}
	if anchored {
		ok, _ := path.Match(pattern, rel)
		return ok
	}
	segments := strings.Split(rel, "/")
	for i, segment := range segments {
		if ok, _ := path.Match(pattern, segment); ok {
			return true
		}
		if ok, _ := path.Match(pattern, strings.Join(segments[i:], "/")); ok {
			return true
		}
	}
	return false
}
