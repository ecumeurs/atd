package workspace

import "path/filepath"

// Entry is a project as the workspace file lists it.
type Entry struct {
	Name       string   `json:"name"`
	Path       string   `json:"path"`
	ConfigPath string   `json:"config_path,omitempty"`
	DocsPath   string   `json:"docs_path,omitempty"`
	CodePaths  []string `json:"code_paths,omitempty"`
}

// WorkspaceConfig is the content of a workspace file, as it is written.
type WorkspaceConfig struct {
	WorkspaceName   string                 `json:"workspace_name"`
	WorkspaceRoot   string                 `json:"workspace_root"`
	Projects        []Entry                `json:"projects"`
	SharedLibraries map[string]string      `json:"shared_libraries,omitempty"`
	CommonSettings  map[string]interface{} `json:"common_settings,omitempty"`
	LoadedFrom      string                 `json:"-"` // directory of the file
}

// Workspace is a group of projects.
type Workspace struct {
	WorkspaceConfig
}

// Root is the absolute path the entries' paths start from.
func (ws *Workspace) Root() string { return within(ws.LoadedFrom, ws.WorkspaceRoot) }

// Dir is the absolute path of a listed project.
func (ws *Workspace) Dir(e Entry) string { return within(ws.Root(), e.Path) }

func within(base, path string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(base, path)
}
