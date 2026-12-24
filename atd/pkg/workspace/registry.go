package workspace

import (
	"fmt"
	"slices"
)

// Atom is what identifies an atom: its project and its ID there. Atoms of the
// same References compare with ==.
// @spec-link [[specification_atd_atom_reference]]
type Atom struct {
	Project *Project
	ID      string
}

// References tells what the references written in the files of one project, or
// typed in it, mean. It lists the atoms of another project the first time one of
// them is asked for.
type References struct {
	own      *Project
	projects map[string]*Project            // by root
	files    map[*Project]map[string]string // the file of each ID
}

// NewReferences reads the references of a project whose atoms are given.
func NewReferences(own *Project, atoms []AtomFile) (*References, error) {
	r := &References{
		own:      own,
		projects: map[string]*Project{own.Root: own},
		files:    map[*Project]map[string]string{own: byID(atoms)},
	}
	if own.Workspace == nil {
		return r, nil
	}
	others, err := own.Workspace.All()
	if err != nil {
		return nil, err
	}
	for _, p := range others {
		if r.projects[p.Root] == nil {
			r.projects[p.Root] = p
		}
	}
	return r, nil
}

// All returns the project of the workspace's root, then the listed ones, each
// once, less those that are not on this machine.
func (ws *Workspace) All() ([]*Project, error) {
	if ws == nil {
		return nil, ErrNoWorkspace
	}
	listed, err := ws.Listed()
	if err != nil {
		return nil, err
	}
	var all []*Project
	if isDir(ws.Root()) {
		root, err := ws.projectAt(ws.Root())
		if err != nil {
			return nil, err
		}
		all = append(all, root)
	}
	for _, p := range listed {
		if !slices.ContainsFunc(all, func(seen *Project) bool { return seen.Root == p.Root }) {
			all = append(all, p)
		}
	}
	return all, nil
}

// byID keeps the last of two files with one ID.
func byID(atoms []AtomFile) map[string]string {
	files := map[string]string{}
	for _, a := range atoms {
		files[a.ID] = a.Path
	}
	return files
}

// filesOf returns the file of each atom of a project.
func (r *References) filesOf(p *Project) (map[string]string, error) {
	if files, known := r.files[p]; known {
		return files, nil
	}
	atoms, err := p.Atoms()
	if err != nil {
		return nil, err
	}
	r.files[p] = byID(atoms)
	return r.files[p], nil
}

// File is the path of an atom's file.
func (r *References) File(a Atom) string { return r.files[a.Project][a.ID] }

// Text is the reference to an atom as the project's own files write it.
func (r *References) Text(a Atom) string {
	if a.Project == r.own {
		return a.ID
	}
	return a.Project.Name + ":" + a.ID
}

// named returns the project a prefix stands for: nil when there is none so
// called, or when it can't be looked in, and then why.
func (r *References) named(prefix string) (p *Project, listed bool, why string) {
	ws := r.own.Workspace
	if ws == nil {
		return nil, true, "no workspace is loaded"
	}
	root := ws.Root()
	if prefix != SharedName && prefix != parentName {
		i := slices.IndexFunc(ws.Projects, func(e Entry) bool { return e.Name == prefix })
		if i < 0 {
			return nil, false, ""
		}
		root = ws.Dir(ws.Projects[i])
	}
	if p := r.projects[root]; p != nil {
		return p, true, ""
	}
	return nil, true, fmt.Sprintf("project '%s' is not on this machine", prefix)
}
