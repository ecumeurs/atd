package exploration

import (
	"atd-tools/config"
	"atd-tools/pkg/atom"
	"atd-tools/pkg/workspace"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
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

// of ties the explorer to its project and to the workspace around it.
func (e *Explorer) of(p *workspace.Project) *Explorer {
	e.project, e.ProjectRoot, e.DocsDir = p, p.Root, p.DocsDir
	if p.Workspace == nil {
		return e
	}
	idx, err := p.Workspace.BuildIndex()
	if err != nil {
		e.err = err
		return e
	}
	e.Workspace, e.Index = p.Workspace, idx
	e.Resolver = workspace.NewResolver(p.Workspace, idx, p.Name)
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

	e.Graph = &DependencyGraph{Atoms: make(map[string]*atom.AtomData)}
	e.others = nil
	e.SpecLinks = []SpecLink{}
	e.TestLinks = []TestLink{}
	e.Unresolved = nil
	e.Unchecked = nil
	e.Scans = nil
	CrawlDocs(atoms, e.Graph)
	e.CrawlSrc(files)
	return nil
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
	e.dropProse(fs)
	return fs, nil
}

// dropProse removes from a scan the tags written without brackets whose word
// is no atom's id: they are sentences about the syntax, not links.
//
// @spec-link [[specification_atd_link_placement]]
func (e *Explorer) dropProse(fs *links.FileScan) {
	var tags []links.Tag
	for _, t := range fs.Tags {
		if !t.Bare || e.namesAtom(t.ID) {
			tags = append(tags, t)
		}
	}
	fs.Tags = tags
}

// namesAtom reports whether an id written in a tag is that of an atom, or of
// atoms in several projects of the workspace.
func (e *Explorer) namesAtom(id string) bool {
	if _, found := e.resolveTagID(id); found {
		return true
	}
	if e.Resolver == nil {
		return false
	}
	_, err := e.Resolver.Resolve(id)
	return errors.Is(err, workspace.ErrAmbiguousAtom)
}

// LoadWorkspace reads every project of the workspace into one graph.
func (e *Explorer) LoadWorkspace(force bool) error {
	if e.err != nil {
		return e.err
	}
	if e.Workspace == nil {
		return fmt.Errorf("no workspace active")
	}

	e.Graph = &DependencyGraph{Atoms: make(map[string]*atom.AtomData)}

	for atomID, loc := range e.Index.ByID {
		a, err := atom.Parse(loc.Path)
		if err != nil {
			continue
		}

		prefixedID := atomID
		if loc.Project != "" && loc.Project != "shared" {
			prefixedID = fmt.Sprintf("%s:%s", loc.Project, atomID)
		}

		e.Graph.Atoms[prefixedID] = &a
	}

	projects, err := e.Workspace.Listed()
	if err != nil {
		return err
	}
	for _, p := range projects {
		files, err := p.Files()
		if err != nil {
			return err
		}
		projExplorer := newProjectExplorer(p)
		if projExplorer.err != nil {
			return projExplorer.err
		}
		projExplorer.Graph = e.Graph
		projExplorer.CrawlSrc(slices.DeleteFunc(files, func(rel string) bool {
			return isBelow(filepath.Join(p.Root, rel), p.DocsDir)
		}))

		maps.Copy(e.Graph.Atoms, projExplorer.others)
		e.SpecLinks = append(e.SpecLinks, projExplorer.SpecLinks...)
		e.TestLinks = append(e.TestLinks, projExplorer.TestLinks...)
	}

	return nil
}

func isBelow(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && filepath.IsLocal(rel)
}

// extractLinks records the tags of one file whose content is already in
// memory.
func (e *Explorer) extractLinks(relPath string, contentStr string) {
	if e.Scans == nil {
		e.Scans = map[string]*links.FileScan{}
	}
	var opts links.Options
	if e.Config != nil {
		opts.E2EPatterns = e.Config.E2EPaths
	}
	e.addScan(links.ScanFile(relPath, []byte(contentStr), opts))
}

// ResolveTagID maps the ID written in a tag to the graph's ID for it.
func (e *Explorer) ResolveTagID(atomID string) (string, bool) { return e.resolveTagID(atomID) }

// resolveTagID maps the ID written in a tag to the graph's ID for it.
func (e *Explorer) resolveTagID(atomID string) (string, bool) {
	if e.Resolver != nil {
		parsed, err := e.Resolver.Resolve(atomID)
		if err == nil && parsed.Location != nil {
			if parsed.Type == workspace.ReferenceCrossProject {
				return fmt.Sprintf("%s:%s", parsed.Project, parsed.AtomID), true
			}
			return parsed.AtomID, true
		}
		return "", false
	}
	if _, exists := e.Graph.Atoms[atomID]; exists {
		return atomID, true
	}
	return "", false
}

// addScan records one file's tags: those that name a known atom become
// spec or test links carrying the declaration they sit on, the others are
// kept as unresolved so they can be reported instead of vanishing.
func (e *Explorer) addScan(fs *links.FileScan) {
	e.dropProse(fs)
	if len(fs.Tags) == 0 {
		return
	}
	e.Scans[fs.File] = fs
	for _, t := range fs.Tags {
		targetID, found := e.resolveTagID(t.ID)
		var node *atom.AtomData
		if found {
			if n, err := e.ResolveAtom(targetID); err == nil {
				node = n
			}
		}
		if node == nil {
			// A tag without brackets still here names an atom that can't
			// be read: it is not reported as broken.
			switch {
			case t.Bare:
			case e.Resolver == nil && strings.Contains(t.ID, ":"):
				// "project:id" names an atom of another project. Without
				// a workspace loaded there is nothing to check it
				// against, so it is neither a link nor a broken one.
				e.Unchecked = append(e.Unchecked, t)
			default:
				e.Unresolved = append(e.Unresolved, t)
			}
			continue
		}
		if t.Kind == "spec" {
			node.Implementations = append(node.Implementations, fmt.Sprintf("%s:%d", fs.File, t.Line))
			e.SpecLinks = append(e.SpecLinks, SpecLink{AtomID: targetID, FilePath: fs.File, Line: t.Line, Tag: t, InTest: fs.IsTest, E2E: fs.IsE2E})
		} else {
			node.HasTests = true
			e.TestLinks = append(e.TestLinks, TestLink{AtomID: targetID, TestFile: fs.File, Line: t.Line, Tag: t, E2E: fs.IsE2E})
		}
	}
}

// Node returns the atom known by an id as ResolveTagID or CanonicalAtomID gives
// it: one of the project's own, or one of another project already looked up.
func (e *Explorer) Node(id string) (*atom.AtomData, bool) {
	if node, ok := e.Graph.Atoms[id]; ok {
		return node, true
	}
	node, ok := e.others[id]
	return node, ok
}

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
