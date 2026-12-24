package exploration

import (
	"atd-tools/config"
	"atd-tools/pkg/atom"
	"atd-tools/pkg/workspace"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"

	"atd-tools/pkg/links"
)

var (
	specLinkRegex = regexp.MustCompile(`@spec-link\s+\[?\[?([a-zA-Z0-9_\-\.\:]+)\]?\]?`)
	testLinkRegex = regexp.MustCompile(`@test-link\s+\[?\[?([a-zA-Z0-9_\-\.\:]+)\]?\]?`)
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

	ws, _ := workspace.LoadWorkspace(root)
	var idx *workspace.AtomIndex
	var resolver *workspace.Resolver
	if ws != nil {
		idx, _ = ws.BuildIndex()
		currentProj := ws.FindProjectByCWD(root)
		projName := ""
		if currentProj != nil {
			projName = currentProj.Name
		}
		resolver = workspace.NewResolver(ws, idx, projName)
	}

	return &Explorer{
		ProjectRoot: root,
		DocsDir:     docsDir,
		Workspace:   ws,
		Index:       idx,
		Resolver:    resolver,
		Config:      cfg,
	}
}

func (e *Explorer) Load(force bool) error {
	if !force && e.Graph != nil {
		return nil
	}

	e.Graph = &DependencyGraph{Atoms: make(map[string]*atom.AtomData)}
	e.SpecLinks = []SpecLink{}
	e.TestLinks = []TestLink{}
	e.Unresolved = nil
	e.Unchecked = nil
	e.Scans = map[string]*links.FileScan{}

	files, err := e.ListFiles()
	if err != nil {
		return err
	}

	var sources []string
	for _, relPath := range files {
		absPath := filepath.Join(e.ProjectRoot, relPath)
		if strings.HasSuffix(relPath, ".atom.md") {
			a, err := atom.Parse(absPath)
			if err != nil {
				id, _, _, metaErr := atom.ParseMeta(absPath)
				if metaErr == nil && id != "" {
					e.Graph.Atoms[id] = &atom.AtomData{
						ID:       id,
						FilePath: absPath,
					}
				}
				continue
			}
			node := a
			e.Graph.Atoms[a.ID] = &node
			continue
		}
		if e.scannable(relPath) {
			sources = append(sources, relPath)
		}
	}

	for _, fs := range e.scanFiles(sources) {
		e.addScan(fs)
	}
	return nil
}

// scannable reports whether a file is read for link tags: source of any
// language the scanner knows, plus whatever extensions the project lists.
func (e *Explorer) scannable(relPath string) bool {
	if strings.HasSuffix(relPath, ".md") {
		return false
	}
	return links.Scannable(relPath) || e.Config.SupportedExtensions[filepath.Ext(relPath)]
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

func (e *Explorer) LoadWorkspace(force bool) error {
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

	for _, p := range e.Workspace.Projects {
		absProjPath := p.Path
		if !filepath.IsAbs(absProjPath) {
			absProjPath = filepath.Join(e.Workspace.LoadedFrom, p.Path)
		}

		codePaths := p.CodePaths
		if len(codePaths) == 0 {
			codePaths = []string{"."}
		}

		docsDir := p.DocsPath
		if docsDir == "" {
			docsDir = "docs/"
		}

		projExplorer := NewExplorer(absProjPath, "")
		projExplorer.Graph = e.Graph
		ignore := newGitignoreMatcher(absProjPath)

		for _, cp := range codePaths {
			absCP := cp
			if !filepath.IsAbs(absCP) {
				absCP = filepath.Join(absProjPath, absCP)
			}

			filepath.Walk(absCP, func(path string, info os.FileInfo, err error) error {
				if err != nil || info.IsDir() {
					return nil
				}
				rel, err := filepath.Rel(absProjPath, path)
				if err != nil {
					return nil
				}
				if shouldSkipDiscoveredPath(rel, docsDir, ignore) {
					return nil
				}
				projExplorer.loadFileLinks(rel)
				return nil
			})
		}

		e.SpecLinks = append(e.SpecLinks, projExplorer.SpecLinks...)
		e.TestLinks = append(e.TestLinks, projExplorer.TestLinks...)
	}

	return nil
}

func (e *Explorer) loadFileLinks(relPath string) {
	if !e.scannable(relPath) {
		return
	}
	if e.Scans == nil {
		e.Scans = map[string]*links.FileScan{}
	}
	for _, fs := range e.scanFiles([]string{relPath}) {
		e.addScan(fs)
	}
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

func (e *Explorer) ListFiles() ([]string, error) {
	var files []string

	ignore := newGitignoreMatcher(e.ProjectRoot)

	err := filepath.Walk(e.ProjectRoot, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			// Never descend into a directory whose every file would be
			// skipped below: .git and node_modules hold most of the files
			// of a project and none of its source.
			if path != e.ProjectRoot && skipDiscoveredDir(info.Name()) {
				return filepath.SkipDir
			}
			return nil
		}

		rel, err := filepath.Rel(e.ProjectRoot, path)
		if err != nil {
			return nil
		}

		// Docs are intentionally NOT excluded here: .atom.md files live
		// under the docs directory and Load() relies on ListFiles() to
		// surface them for atom parsing.
		if shouldSkipDiscoveredPath(rel, "", ignore) {
			return nil
		}

		files = append(files, rel)
		return nil
	})

	return files, err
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
