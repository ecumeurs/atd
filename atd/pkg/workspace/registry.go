package workspace

import (
	"slices"
	"sync"
)

// AtomLocation describes where an atom is located.
type AtomLocation struct {
	Project string
	Path    string
	Exists  bool
}

// AtomIndex maps atom IDs to their location across the workspace.
type AtomIndex struct {
	sync.RWMutex
	ByID       map[string]*AtomLocation // "atom_id" -> location
	ByProject  map[string][]string      // "project_name" -> ["atom1_id", "atom2_id"]
	Duplicates map[string][]string      // "atom_id" -> every non-shared project that declares it, in registration order; len > 1 means ambiguous
}

// BuildIndex scans all projects in the workspace and builds the atom index.
func (ws *Workspace) BuildIndex() (*AtomIndex, error) {
	idx := &AtomIndex{
		ByID:       make(map[string]*AtomLocation),
		ByProject:  make(map[string][]string),
		Duplicates: make(map[string][]string),
	}

	root, err := ws.projectAt(ws.Root())
	if err != nil {
		return nil, err
	}
	atoms, err := root.Atoms()
	if err != nil {
		return nil, err
	}
	if len(atoms) > 0 {
		idx.add(SharedName, atoms)
	}

	projects, err := ws.Listed()
	if err != nil {
		return nil, err
	}
	for _, project := range projects {
		atoms, err := project.Atoms()
		if err != nil {
			return nil, err
		}
		for _, id := range idx.add(project.Name, atoms) {
			idx.Duplicates[id] = append(idx.Duplicates[id], project.Name)
		}
	}

	return idx, nil
}

// add records a project's atoms and returns their IDs, each once. An ID that is
// already there keeps its place.
func (idx *AtomIndex) add(project string, atoms []AtomFile) []string {
	ids := []string{}
	for _, a := range atoms {
		ids = append(ids, a.ID)
		if _, exists := idx.ByID[a.ID]; !exists {
			idx.ByID[a.ID] = &AtomLocation{Project: project, Path: a.Path, Exists: true}
		}
	}
	slices.Sort(ids)
	ids = slices.Compact(ids)
	idx.ByProject[project] = ids
	return ids
}

// FindAtom searches the workspace for an atom by ID.
func (idx *AtomIndex) FindAtom(atomID string) *AtomLocation {
	idx.RLock()
	defer idx.RUnlock()
	return idx.ByID[atomID]
}

// AmbiguousProjects returns every project that declares atomID, in
// registration order, when more than one does -- an empty/nil slice means the
// id is unique (or absent) across the workspace's projects.
func (idx *AtomIndex) AmbiguousProjects(atomID string) []string {
	idx.RLock()
	defer idx.RUnlock()
	if projects := idx.Duplicates[atomID]; len(projects) > 1 {
		return projects
	}
	return nil
}

// FindAtomInProject finds an atom in a specific project.
func (idx *AtomIndex) FindAtomInProject(projectName, atomID string) *AtomLocation {
	idx.RLock()
	defer idx.RUnlock()

	loc, ok := idx.ByID[atomID]
	if ok && loc.Project == projectName {
		return loc
	}

	// Also check if it's in this project's list (in case of collisions where ByID only stored one)
	// Actually, better to have a more robust ByID if collisions are allowed.
	// For now, let's keep it simple.
	return nil
}

// FindAtomInWorkspaceRoot finds an atom in the shared/shared root docs folder.
func (idx *AtomIndex) FindAtomInWorkspaceRoot(atomID string) *AtomLocation {
	return idx.FindAtomInProject("shared", atomID)
}
