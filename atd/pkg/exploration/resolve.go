package exploration

import (
	"errors"
	"fmt"
	"strings"

	"atd-tools/pkg/atom"
	"atd-tools/pkg/workspace"
)

// CanonicalAtomID maps an ID typed on the command line to the reference the
// project's files write for that atom.
func (e *Explorer) CanonicalAtomID(typed string) (string, error) {
	a, err := e.refs.Typed(typed)
	if err != nil {
		return "", e.suggesting(err)
	}
	return e.refs.Text(a), nil
}

// ResolveTagID maps the reference written in a tag to the one the graph and the
// links know its atom by, "x" or "project:x".
func (e *Explorer) ResolveTagID(ref string) (string, bool) {
	a, err := e.refs.Written(ref, e.project)
	if err != nil {
		return "", false
	}
	return e.refs.Text(a), true
}

// ResolveAtom returns the atom that a reference written in one of the project's
// files means.
func (e *Explorer) ResolveAtom(ref string) (*atom.AtomData, error) {
	a, err := e.refs.Written(ref, e.project)
	if err != nil {
		return nil, e.suggesting(err)
	}
	return e.data(a)
}

// Node returns the atom known by an ID as ResolveTagID or CanonicalAtomID gives
// it.
func (e *Explorer) Node(id string) (*atom.AtomData, bool) {
	if node, own := e.Graph.Atoms[id]; own {
		return node, true
	}
	if e.refs == nil {
		return nil, false
	}
	node, err := e.ResolveAtom(id)
	return node, err == nil
}

// data returns the content of an atom: the graph's for the project's own, and
// for another's what its file says, read once and kept out of the graph.
func (e *Explorer) data(a workspace.Atom) (*atom.AtomData, error) {
	if node, own := e.Graph.Atoms[a.ID]; own && a.Project == e.project {
		return node, nil
	}
	if node, known := e.others[a]; known {
		return node, nil
	}
	node, err := readAtom(e.refs.File(a))
	if err != nil {
		return nil, fmt.Errorf("atom '%s' can't be read: %w", e.refs.Text(a), err)
	}
	if e.others == nil {
		e.others = map[workspace.Atom]*atom.AtomData{}
	}
	e.others[a] = node
	return node, nil
}

// suggesting completes the error of an unknown atom whose right spelling is not
// known with the project's closest ID, a likely typo.
func (e *Explorer) suggesting(err error) error {
	var unknown *workspace.Unknown
	if !errors.As(err, &unknown) || len(unknown.Instead) > 0 || strings.Contains(unknown.Ref, ":") {
		return err
	}
	if closest := e.closestAtomID(unknown.Ref); closest != "" {
		unknown.Instead = []string{closest}
	}
	return err
}
