package workspace

import (
	"fmt"
	"path/filepath"

	"atd-tools/config"
)

// SharedName is the name of the workspace root's project when no entry lists it.
const SharedName = "shared"

// Project is one project, alone or of a workspace.
// @spec-link [[module_atd_projects]]
type Project struct {
	// Name is empty for a project no workspace lists.
	Name string
	// Root and DocsDir are absolute.
	Root    string
	DocsDir string
	// Settings are anchored at Root.
	Settings config.Config
	// Workspace is nil when no workspace file is above Root.
	Workspace *Workspace
}

// Load chooses the current project and makes its settings the active ones: the
// listed project called name, or the one dir belongs to when name is empty.
// @spec-link [[module_atd_projects]]
func Load(dir, name string) (*Project, error) {
	var p *Project
	var err error
	if name == "" {
		p, err = Open(dir)
	} else {
		p, err = OpenNamed(dir, name)
	}
	if err != nil {
		return nil, err
	}
	config.Restore(p.Settings)
	return p, nil
}

// Current is the project of the active settings.
func Current() (*Project, error) {
	return With(config.ProjectRoot(), config.DocsDir(), config.Snapshot())
}

// Open returns the project dir belongs to.
// @spec-link [[module_atd_projects]]
func Open(dir string) (*Project, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	ws, err := around(abs)
	if err != nil {
		return nil, err
	}
	for d := range upward(abs) {
		if hasConfig(d) || ws.entryAt(d) != nil {
			return ws.projectAt(d)
		}
	}
	if ws != nil {
		return ws.projectAt(ws.Root())
	}
	return ws.projectAt(abs)
}

// OpenNamed returns a project listed in the workspace around dir.
func OpenNamed(dir, name string) (*Project, error) {
	ws, err := LoadWorkspace(dir)
	if err != nil {
		return nil, fmt.Errorf("project '%s': %w", name, err)
	}
	for _, e := range ws.Projects {
		if e.Name != name {
			continue
		}
		if !isDir(ws.Dir(e)) {
			return nil, fmt.Errorf("project '%s' is not on this machine: %s is no directory", name, ws.Dir(e))
		}
		return ws.projectAt(ws.Dir(e))
	}
	return nil, fmt.Errorf("project '%s' not found in workspace %s", name, filepath.Join(ws.LoadedFrom, FileName))
}

// With returns the project at root, read with these settings and this docs path
// instead of its own. A relative docs path starts from the root.
func With(root, docsDir string, settings config.Config) (*Project, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	docsDir = within(root, docsDir)
	ws, err := around(root)
	if err != nil {
		return nil, err
	}
	return &Project{Name: ws.nameAt(root), Root: root, DocsDir: docsDir, Settings: settings, Workspace: ws}, nil
}

// Listed returns the listed projects whose directory is there: none without a
// workspace.
func (ws *Workspace) Listed() ([]*Project, error) {
	if ws == nil {
		return nil, nil
	}
	var out []*Project
	for _, e := range ws.Projects {
		if !isDir(ws.Dir(e)) {
			continue
		}
		p, err := ws.projectAt(ws.Dir(e))
		if err != nil {
			return nil, err
		}
		p.Name = e.Name
		out = append(out, p)
	}
	return out, nil
}

// projectAt returns the project whose root is given, with its own settings. ws
// is nil when there is no workspace.
// @spec-link [[rule_atd_project_own_settings]]
func (ws *Workspace) projectAt(root string) (*Project, error) {
	entry := ws.entryAt(root)
	file := filepath.Join(root, config.FileName)
	if entry != nil && entry.ConfigPath != "" {
		file = within(ws.Root(), entry.ConfigPath)
	}

	settings, marked := config.Default(), entry != nil
	switch {
	case isFile(file):
		var err error
		if settings, err = config.Read(file); err != nil {
			return nil, err
		}
		marked = true
	case entry != nil:
		settings.DocsPath = entry.DocsPath
	}
	settings = settings.Anchored(root, !marked)
	return &Project{Name: ws.nameAt(root), Root: root, DocsDir: settings.DocsLocation(), Settings: settings, Workspace: ws}, nil
}

func (ws *Workspace) entryAt(dir string) *Entry {
	if ws == nil {
		return nil
	}
	for i := range ws.Projects {
		if ws.Dir(ws.Projects[i]) == dir {
			return &ws.Projects[i]
		}
	}
	return nil
}

func (ws *Workspace) nameAt(root string) string {
	if e := ws.entryAt(root); e != nil {
		return e.Name
	}
	if ws != nil && ws.Root() == root {
		return SharedName
	}
	return ""
}

func hasConfig(dir string) bool { return isFile(filepath.Join(dir, config.FileName)) }
