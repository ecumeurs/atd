package workspace

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// parentName is the other way to write SharedName in a reference.
const parentName = "parent"

// Unknown is the error of a reference that names no atom.
type Unknown struct {
	Ref string
	// Unlisted is the project it names, when the workspace lists none so called.
	Unlisted string
	// Instead holds the references that may be meant: more than one when several
	// projects have the atom.
	Instead []string
}

func (u *Unknown) Error() string {
	msg := fmt.Sprintf("atom '%s' not found", u.Ref)
	if u.Unlisted != "" {
		msg += fmt.Sprintf(": the workspace lists no project '%s'", u.Unlisted)
	}
	return msg + u.DidYouMean("'", "'")
}

// DidYouMean asks about what may be meant, each between the two marks. It is
// empty when nothing is.
func (u *Unknown) DidYouMean(open, end string) string {
	if len(u.Instead) == 0 {
		return ""
	}
	return " (did you mean " + open + strings.Join(u.Instead, end+" or "+open) + end + "?)"
}

// NotChecked is the error of a reference to a project that cannot be looked in.
type NotChecked struct{ Ref, Why string }

func (n *NotChecked) Error() string { return fmt.Sprintf("atom '%s' not checked: %s", n.Ref, n.Why) }

// Written returns the atom that a reference, with or without its brackets,
// means in a file of the given project. The error is an *Unknown, a *NotChecked,
// or that of a project that can't be read.
// @spec-link [[specification_atd_atom_reference]]
func (r *References) Written(ref string, in *Project) (Atom, error) {
	if known := r.projects[in.Root]; known != nil {
		in = known
	}
	ref = unbracketed(ref)
	project, id := in, ref
	if prefix, rest, qualified := strings.Cut(ref, ":"); qualified {
		id = rest
		named, listed, why := r.named(prefix)
		if !listed {
			return Atom{}, r.unknown(ref, id, prefix, nil, in)
		}
		if named == nil {
			return Atom{}, &NotChecked{Ref: ref, Why: why}
		}
		project = named
	}
	files, err := r.filesOf(project)
	if err != nil {
		return Atom{}, err
	}
	if _, found := files[id]; found {
		return Atom{Project: project, ID: id}, nil
	}
	return Atom{}, r.unknown(ref, id, "", project, in)
}

// Typed returns the atom meant by an ID typed on the command line, as Written
// does, or else without the type its ID starts with.
// @spec-link [[specification_atd_atom_reference]]
func (r *References) Typed(ref string) (Atom, error) {
	a, err := r.Written(ref, r.own)
	var unknown *Unknown
	if !errors.As(err, &unknown) {
		return a, err
	}
	ref = unbracketed(ref)
	id := ref[strings.Index(ref, ":")+1:]
	if bare, typed := withoutType(id); typed {
		if a, bareErr := r.Written(strings.TrimSuffix(ref, id)+bare, r.own); bareErr == nil {
			return a, nil
		}
	}
	return Atom{}, err
}

// unknown is the error for an ID that a project hasn't, with the references that
// have it. The project is nil when the workspace lists none so called.
func (r *References) unknown(ref, id, unlisted string, project, in *Project) error {
	u := &Unknown{Ref: ref, Unlisted: unlisted}
	ids := []string{id}
	if bare, typed := withoutType(id); typed {
		ids = append(ids, bare)
		if project != nil && r.files[project][bare] != "" {
			u.Instead = []string{strings.TrimSuffix(ref, id) + bare}
			return u
		}
	}
	for _, id := range ids {
		instead, err := r.having(id, in)
		if err != nil {
			return err
		}
		if len(instead) > 0 {
			u.Instead = instead
			break
		}
	}
	return u
}

// having returns the references that a file of a project can write to the atoms
// with an ID: its own, else those of the other projects.
func (r *References) having(id string, in *Project) ([]string, error) {
	files, err := r.filesOf(in)
	if err != nil {
		return nil, err
	}
	if _, found := files[id]; found {
		return []string{id}, nil
	}
	if r.own.Workspace == nil {
		return nil, nil
	}
	var refs []string
	for _, p := range r.projects {
		if named, _, _ := r.named(p.Name); named != p {
			continue // no reference can name it
		}
		files, err := r.filesOf(p)
		if err != nil {
			return nil, err
		}
		if _, found := files[id]; found {
			refs = append(refs, p.Name+":"+id)
		}
	}
	slices.Sort(refs)
	return refs, nil
}

func unbracketed(ref string) string {
	return strings.TrimSpace(strings.Trim(strings.TrimSpace(ref), "[]"))
}

// typePrefixes are the types, some in a short form, that an ID may start with.
var typePrefixes = []string{
	"requirement", "rule", "api", "mech", "mechanic", "ui", "entity", "module",
	"domain", "us", "usecase", "user_story", "vision", "contract", "workflow",
}

// withoutType drops the type an ID starts with.
func withoutType(id string) (string, bool) {
	for _, prefix := range typePrefixes {
		if rest, typed := strings.CutPrefix(id, prefix+"_"); typed && rest != "" {
			return rest, true
		}
	}
	return "", false
}
