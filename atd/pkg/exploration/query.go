package exploration

import (
	"atd-tools/pkg/atom"
	"fmt"
	"strings"
)

// queryFields reads each field a query can search in.
var queryFields = map[string]func(*atom.AtomData) string{
	"id":         func(a *atom.AtomData) string { return a.ID },
	"name":       func(a *atom.AtomData) string { return a.HumanName },
	"human_name": func(a *atom.AtomData) string { return a.HumanName },
	"status":     func(a *atom.AtomData) string { return a.Status },
	"layer":      func(a *atom.AtomData) string { return a.Layer },
	"type":       func(a *atom.AtomData) string { return a.Type },
	"tags":       func(a *atom.AtomData) string { return strings.Join(a.Tags, ",") },
}

// CheckQueryField refuses a field Query can't search in. No field at all is
// accepted: the query then looks in the id, the name and the tags.
// @spec-link [[service_atd_query]]
func CheckQueryField(field string) error {
	if field == "" || queryFields[strings.ToLower(field)] != nil {
		return nil
	}
	return fmt.Errorf("unknown field %q: the fields query knows are id, name (or human_name), status, layer, type, tags", field)
}

func (e *Explorer) Query(field, search string) []*atom.AtomData {
	var matches []*atom.AtomData
	search = strings.ToLower(search)

	// DEPRECATED atoms are skipped unless the query filters on status (asking
	// for them by name) or is an id lookup.
	// @spec-link [[specification_atd_atom_retirement]]
	f := strings.ToLower(field)
	includeDeprecated := f == "status" || f == "id"

	for _, a := range e.Graph.Atoms {
		if !includeDeprecated && atom.IsDeprecated(a.Status) {
			continue
		}
		match := false
		if field == "" {
			if strings.Contains(strings.ToLower(a.ID), search) ||
				strings.Contains(strings.ToLower(a.HumanName), search) {
				match = true
			} else {
				for _, t := range a.Tags {
					if strings.Contains(strings.ToLower(t), search) {
						match = true
						break
					}
				}
			}
		} else if value := queryFields[f]; value != nil {
			match = strings.Contains(strings.ToLower(value(a)), search)
		}

		if match {
			matches = append(matches, a)
		}
	}
	return matches
}