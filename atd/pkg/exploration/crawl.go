package exploration

import (
	"path/filepath"
	"strings"

	"atd-tools/pkg/atom"
	"atd-tools/pkg/links"
	"atd-tools/pkg/workspace"
)

// CrawlDocs reads the given atom files into the graph, by the ID their name
// gives. A file that can't be read as an atom keeps its place there when its id
// field can be made out.
// @spec-link [[mechanic_atd_exploration_graph]]
func CrawlDocs(files []workspace.AtomFile, graph *DependencyGraph) {
	CrawlDocsWithTag(files, graph, "")
}

// CrawlDocsWithTag is CrawlDocs, marking each atom with its project's name.
func CrawlDocsWithTag(files []workspace.AtomFile, graph *DependencyGraph, projectName string) {
	for _, f := range files {
		a, err := readAtom(f.Path)
		if err != nil {
			continue
		}
		if projectName != "" {
			if a.Metadata == nil {
				a.Metadata = make(map[string]string)
			}
			a.Metadata["project"] = projectName
		}
		graph.Atoms[f.ID] = a
	}
}

// readAtom reads an atom's file, or only its id field when the rest can't be.
func readAtom(path string) (*atom.AtomData, error) {
	a, err := atom.Parse(path)
	if err != nil {
		id, _, _, metaErr := atom.ParseMeta(path)
		if metaErr != nil || id == "" {
			return nil, err
		}
		a = atom.AtomData{ID: id, FilePath: path}
	}
	return &a, nil
}

// CrawlWorkspaceDocs reads the atoms of every listed project into one graph.
func CrawlWorkspaceDocs(ws *workspace.Workspace, graph *DependencyGraph) error {
	projects, err := ws.Listed()
	if err != nil {
		return err
	}
	for _, p := range projects {
		files, err := p.Atoms()
		if err != nil {
			return err
		}
		CrawlDocsWithTag(files, graph, p.Name)
	}
	return nil
}

// CrawlSrc reads the link tags of the given project-relative files, those that
// are no source being passed over. The atoms must be in the graph.
// @spec-link [[mechanic_atd_exploration_graph]]
func (e *Explorer) CrawlSrc(files []string) error {
	if e.Scans == nil {
		e.Scans = map[string]*links.FileScan{}
	}
	var sources []string
	for _, rel := range files {
		if e.scannable(rel) {
			sources = append(sources, rel)
		}
	}
	for _, fs := range e.scanFiles(sources) {
		if err := e.addScan(fs); err != nil {
			return err
		}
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
