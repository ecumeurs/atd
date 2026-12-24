package exploration

import (
	"atd-tools/config"
	"atd-tools/pkg/atom"
	"atd-tools/pkg/workspace"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"

	"atd-tools/pkg/links"
)

func NewExplorer(root, docsDir string) *Explorer {
	// config.Snapshot() takes config.ActiveConfig's lock and returns a value
	// copy, unlike &config.ActiveConfig which aliases the live, mutable
	// global. See the comment in NewExplorerWithConfig for why a copy is
	// required here regardless of what the caller passes in.
	snap := config.Snapshot()
	return NewExplorerWithConfig(root, docsDir, &snap)
}

func NewExplorerWithConfig(root, docsDir string, cfg *config.Config) *Explorer {
	if cfg == nil {
		snap := config.Snapshot()
		cfg = &snap
	}
	// Take our own copy rather than keeping cfg's pointer. An Explorer
	// routinely outlives the call that constructed it -- WalkUp/WalkDown
	// (via configuredMaxDepth) read through e.Config well after construction
	// returns. If e.Config still aliased a mutable Config (the live global,
	// or a pointer some other caller keeps mutating), any later
	// config.Restore/Load from another goroutine (e.g. a t.Parallel() test's
	// cleanup) would race with that read even though the copy here executes
	// under whatever lock the caller holds. A shallow copy is enough: no
	// Explorer code writes through e.Config, and the fields it does read
	// (MaxDepth, BusinessLayerException, HierarchicalOrphanCheck,
	// SupportedExtensions) are never mutated in place -- config.Restore/Load
	// always swap in a whole new Config value rather than editing the old
	// one, so the copied map headers stay valid.
	cfgCopy := *cfg
	cfg = &cfgCopy

	if root == "" {
		root = config.ProjectRoot()
	}
	if docsDir == "" {
		docsDir = config.DocsDir()
	}

	e := &Explorer{ProjectRoot: root, DocsDir: docsDir, Config: cfg}
	p, err := workspace.With(root, docsDir, *cfg)
	if err != nil {
		e.err = err
		return e
	}
	return e.of(p)
}

// newProjectExplorer explores a project with its own settings.
func newProjectExplorer(p *workspace.Project) *Explorer {
	cfg := p.Settings
	e := &Explorer{Config: &cfg}
	return e.of(p)
}

// of ties the explorer to its project.
func (e *Explorer) of(p *workspace.Project) *Explorer {
	e.project, e.ProjectRoot, e.DocsDir = p, p.Root, p.DocsDir
	return e
}

// Load reads the project's atoms and link tags.
// @spec-link [[rule_atd_atoms_are_those_under_docs_path]]
func (e *Explorer) Load(force bool) error {
	if !force && e.Graph != nil {
		return nil
	}
	if e.err != nil {
		return e.err
	}
	atoms, err := e.project.Atoms()
	if err != nil {
		return err
	}
	files, err := e.project.Files()
	if err != nil {
		return err
	}
	refs, err := workspace.NewReferences(e.project, atoms)
	if err != nil {
		return err
	}

	e.Graph = &DependencyGraph{Atoms: make(map[string]*atom.AtomData)}
	e.refs, e.others = refs, nil
	e.SpecLinks = []SpecLink{}
	e.TestLinks = []TestLink{}
	e.Unresolved = nil
	e.Unchecked = nil
	e.Scans = nil
	CrawlDocs(atoms, e.Graph)
	return e.CrawlSrc(files)
}

// maxScanBytes keeps generated bundles and data dumps out of the scan.
const maxScanBytes = 4 << 20

// scanFiles reads the given project-relative files in parallel and returns
// the scans of those that hold at least one tag, in the order given.
// @spec-link [[specification_atd_link_placement]]
func (e *Explorer) scanFiles(rels []string) []*links.FileScan {
	out := make([]*links.FileScan, len(rels))
	opts := links.Options{E2EPatterns: e.Config.E2EPaths}
	workers := runtime.GOMAXPROCS(0)
	if workers > 8 {
		workers = 8
	}
	var wg sync.WaitGroup
	next := make(chan int)
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range next {
				abs := filepath.Join(e.ProjectRoot, rels[i])
				if info, err := os.Stat(abs); err != nil || info.Size() > maxScanBytes {
					continue
				}
				content, err := os.ReadFile(abs)
				if err != nil || !links.HasTags(content) {
					continue
				}
				out[i] = links.ScanFile(rels[i], content, opts)
			}
		}()
	}
	for i := range rels {
		next <- i
	}
	close(next)
	wg.Wait()

	var scans []*links.FileScan
	for _, fs := range out {
		if fs != nil && len(fs.Tags) > 0 {
			scans = append(scans, fs)
		}
	}
	return scans
}

// ScanOne reads a single project-relative file on demand, whether or not
// it holds tags (used to list a file's declarations). The graph must be
// loaded: it tells a tag from prose.
func (e *Explorer) ScanOne(rel string) (*links.FileScan, error) {
	content, err := os.ReadFile(filepath.Join(e.ProjectRoot, rel))
	if err != nil {
		return nil, err
	}
	fs := links.ScanFile(rel, content, links.Options{E2EPatterns: e.Config.E2EPaths})
	return fs, e.dropProse(fs)
}

// dropProse removes from a scan the tags written without brackets whose word
// is no atom's id: they are sentences about the syntax, not links.
//
// @spec-link [[specification_atd_link_placement]]
func (e *Explorer) dropProse(fs *links.FileScan) error {
	var tags []links.Tag
	for _, t := range fs.Tags {
		if t.Bare {
			_, err := e.refs.Written(t.ID, e.project)
			if namesNone(err) {
				continue
			}
			if err != nil {
				return err
			}
		}
		tags = append(tags, t)
	}
	fs.Tags = tags
	return nil
}

// namesNone reports whether an error says that a reference names no atom, or
// one that was not looked for, rather than that a project can't be read.
func namesNone(err error) bool {
	var unknown *workspace.Unknown
	var unchecked *workspace.NotChecked
	return errors.As(err, &unknown) || errors.As(err, &unchecked)
}

// LoadWorkspace reads every project of the workspace into one graph.
func (e *Explorer) LoadWorkspace(force bool) error {
	if e.err != nil {
		return e.err
	}
	all, err := e.project.Workspace.All()
	if err != nil {
		return err
	}
	atoms := map[*workspace.Project][]workspace.AtomFile{}
	e.Graph = &DependencyGraph{Atoms: make(map[string]*atom.AtomData)}
	seen := map[string]bool{}
	for _, p := range all {
		if atoms[p], err = p.Atoms(); err != nil {
			return err
		}
		prefix := p.Name + ":"
		if p.Root == p.Workspace.Root() {
			prefix = ""
		}
		for _, f := range atoms[p] {
			if a, err := atom.Parse(f.Path); err == nil && !seen[f.ID] {
				e.Graph.Atoms[prefix+f.ID] = &a
			}
			seen[f.ID] = true
		}
	}

	for _, p := range all {
		if p.Name != workspace.SharedName {
			if err := e.addProjectLinks(p, atoms[p]); err != nil {
				return err
			}
		}
	}
	return nil
}

// addProjectLinks adds the tags of one of the workspace's projects, and the
// atoms they name.
func (e *Explorer) addProjectLinks(p *workspace.Project, atoms []workspace.AtomFile) error {
	files, err := p.Files()
	if err != nil {
		return err
	}
	of := newProjectExplorer(p)
	of.Graph = &DependencyGraph{}
	if of.refs, err = workspace.NewReferences(p, atoms); err != nil {
		return err
	}
	err = of.CrawlSrc(slices.DeleteFunc(files, func(rel string) bool {
		return isBelow(filepath.Join(p.Root, rel), p.DocsDir)
	}))
	if err != nil {
		return err
	}
	for a, node := range of.others {
		id := of.refs.Text(a)
		if known := e.Graph.Atoms[id]; known != nil {
			known.Implementations = append(known.Implementations, node.Implementations...)
			known.HasTests = known.HasTests || node.HasTests
			continue
		}
		e.Graph.Atoms[id] = node
	}
	e.SpecLinks = append(e.SpecLinks, of.SpecLinks...)
	e.TestLinks = append(e.TestLinks, of.TestLinks...)
	return nil
}

func isBelow(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && filepath.IsLocal(rel)
}

// extractLinks records the tags of one file whose content is already in
// memory.
func (e *Explorer) extractLinks(relPath string, contentStr string) error {
	if e.Scans == nil {
		e.Scans = map[string]*links.FileScan{}
	}
	var opts links.Options
	if e.Config != nil {
		opts.E2EPatterns = e.Config.E2EPaths
	}
	return e.addScan(links.ScanFile(relPath, []byte(contentStr), opts))
}

// addScan records one file's tags: those that name a known atom become
// spec or test links carrying the declaration they sit on, the others are
// kept as unresolved so they can be reported instead of vanishing.
//
// @spec-link [[rule_atd_unknown_atom_tags_are_reported]]
func (e *Explorer) addScan(fs *links.FileScan) error {
	if err := e.dropProse(fs); err != nil {
		return err
	}
	if len(fs.Tags) == 0 {
		return nil
	}
	e.Scans[fs.File] = fs
	for _, t := range fs.Tags {
		target, err := e.refs.Written(t.ID, e.project)
		var unchecked *workspace.NotChecked
		if errors.As(err, &unchecked) {
			e.Unchecked = append(e.Unchecked, UncheckedTag{Tag: t, Why: unchecked.Why})
			continue
		}
		if namesNone(err) {
			e.Unresolved = append(e.Unresolved, t)
			continue
		}
		if err != nil {
			return err
		}
		node, err := e.data(target)
		if err != nil {
			// A tag without brackets is not reported as broken.
			if !t.Bare {
				e.Unresolved = append(e.Unresolved, t)
			}
			continue
		}
		targetID := e.refs.Text(target)
		if t.Kind == "spec" {
			node.Implementations = append(node.Implementations, fmt.Sprintf("%s:%d", fs.File, t.Line))
			e.SpecLinks = append(e.SpecLinks, SpecLink{AtomID: targetID, FilePath: fs.File, Line: t.Line, Tag: t, InTest: fs.IsTest, E2E: fs.IsE2E})
		} else {
			node.HasTests = true
			e.TestLinks = append(e.TestLinks, TestLink{AtomID: targetID, TestFile: fs.File, Line: t.Line, Tag: t, E2E: fs.IsE2E})
		}
	}
	return nil
}

// Owns reports whether a project-relative file, on disk or not, is the project's
// own rather than that of a project inside it.
func (e *Explorer) Owns(rel string) bool { return e.project.Owns(rel) }

func (e *Explorer) GetGraph() *DependencyGraph {
	return e.Graph
}

func (e *Explorer) GetTestLinks() []TestLink {
	return e.TestLinks
}

func (e *Explorer) SpecLinksForAtom(id string) []SpecLink {
	var out []SpecLink
	for _, sl := range e.SpecLinks {
		if sl.AtomID == id {
			out = append(out, sl)
		}
	}
	return out
}

func (e *Explorer) TestLinksForAtom(id string) []TestLink {
	var out []TestLink
	for _, tl := range e.TestLinks {
		if tl.AtomID == id {
			out = append(out, tl)
		}
	}
	return out
}
