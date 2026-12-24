package exploration

import (
	"atd-tools/config"
	"atd-tools/pkg/atom"
	"fmt"
	"os"
	"sort"
	"strings"
)

// Weave fills the dependents of the project's own atoms from their parents. A
// dependent that belongs to another project is left as it is.
// @spec-link [[mechanic_atd_weave]]
func (e *Explorer) Weave() (string, error) {
	if err := e.Load(false); err != nil {
		return "", err
	}

	// Every reference is read before the first file is written.
	var stripped []string
	parentToDependents := make(map[string][]string)
	keptParents := make(map[string][]string)
	keptDependents := make(map[string][]string)
	for id, a := range e.Graph.Atoms {
		parents, removed, err := e.sortParents(a)
		if err != nil {
			return "", err
		}
		stripped = append(stripped, removed...)
		if len(removed) > 0 {
			keptParents[id] = parents.kept
		}
		for _, parent := range parents.own {
			parentToDependents[parent] = append(parentToDependents[parent], id)
		}
		if keptDependents[id], err = e.othersDependents(a); err != nil {
			return "", err
		}
	}

	edited := 0
	var preserved []string
	for id, a := range e.Graph.Atoms {
		if a.FilePath == "" {
			continue
		}
		deps := parentToDependents[id]
		for _, d := range keptDependents[id] {
			deps = append(deps, d)
			preserved = append(preserved, fmt.Sprintf("%s dependents: [[%s]] -- cross-project reference outside single-project weave's scope, left untouched", id, d))
		}
		deps = dedupeStrings(deps)
		sort.Strings(deps)

		// Without a forbidden link the parents are nil, which leaves them as
		// written: they would be sorted and rendered anew otherwise.
		newParents := keptParents[id]
		changed, err := rewriteAtomLinks(a.FilePath, newParents, deps, "" /* no project ctx */)
		if err != nil {
			return "", err
		}
		if changed {
			edited++
		}
		if newParents != nil {
			a.Parents = newParents
		}
		a.Dependents = deps
	}

	result := fmt.Sprintf("Link Weaving Complete. Updated %d files.", edited)
	result += formatStrippedGovernanceLinks(stripped)
	result += formatPreservedDependentsLinks(preserved)
	config.Log("atd-weave", result)
	return result, nil
}

// othersDependents returns the dependents of an atom that another project holds,
// or may hold.
func (e *Explorer) othersDependents(a *atom.AtomData) ([]string, error) {
	var kept []string
	for _, d := range a.Dependents {
		if !strings.Contains(d, ":") {
			continue
		}
		to, err := e.refs.Written(d, e.project)
		if err != nil && !namesNone(err) {
			return nil, err
		}
		if err != nil || to.Project != e.project {
			kept = append(kept, d)
		}
	}
	return kept, nil
}

// dedupeStrings returns refs with duplicate entries removed, preserving the
// first occurrence's order (callers sort afterward).
func dedupeStrings(refs []string) []string {
	seen := make(map[string]bool, len(refs))
	out := make([]string, 0, len(refs))
	for _, r := range refs {
		if seen[r] {
			continue
		}
		seen[r] = true
		out = append(out, r)
	}
	return out
}

// sortedParents are the parents of an atom that are not forbidden: all of them
// as written, and the IDs of those that are the project's own atoms.
type sortedParents struct{ kept, own []string }

// sortParents tells an atom's parents from its forbidden governance links (all
// of them, if the atom is itself a governance atom), with a human-readable note
// per forbidden link.
// @spec-link [[rule_atd_governance_graph_isolation]]
func (e *Explorer) sortParents(a *atom.AtomData) (sortedParents, []string, error) {
	parents := sortedParents{kept: []string{}}
	var removed []string
	for _, p := range a.Parents {
		ref := strings.Trim(strings.TrimSpace(p), "[]")
		if atom.IsGovernanceType(a.Type) {
			removed = append(removed, fmt.Sprintf("%s (%s) parents: [[%s]] -- a governance atom declares no parents", a.ID, strings.ToUpper(strings.TrimSpace(a.Type)), ref))
			continue
		}
		to, err := e.refs.Written(p, e.project)
		if err != nil && !namesNone(err) {
			return parents, nil, err
		}
		if err == nil {
			// A parent that can't be read is of no known type.
			if node, err := e.data(to); err == nil && atom.IsGovernanceType(node.Type) {
				removed = append(removed, fmt.Sprintf("%s parents: [[%s]] -- governance atoms are never structural ancestry", a.ID, ref))
				continue
			}
			if to.Project == e.project {
				parents.own = append(parents.own, to.ID)
			}
		}
		parents.kept = append(parents.kept, p)
	}
	return parents, removed, nil
}

// formatStrippedGovernanceLinks renders the removal notes appended to weave's
// result text. Weave rewrites files in place, so every dropped link is named
// rather than silently discarded.
func formatStrippedGovernanceLinks(stripped []string) string {
	if len(stripped) == 0 {
		return ""
	}
	sort.Strings(stripped)
	var b strings.Builder
	fmt.Fprintf(&b, "\nRemoved %d forbidden governance link(s) (ATD.md §1.4):", len(stripped))
	for _, s := range stripped {
		fmt.Fprintf(&b, "\n  - %s", s)
	}
	return b.String()
}

// formatPreservedDependentsLinks renders the notes for dependents: entries
// weave carried over verbatim instead of recomputing, because it could not
// verify them this run. Weave rebuilds dependents: from resolvable edges only;
// without this, anything it failed to re-derive would be dropped silently, so
// each kept-but-unverified entry is named instead.
func formatPreservedDependentsLinks(preserved []string) string {
	if len(preserved) == 0 {
		return ""
	}
	sort.Strings(preserved)
	var b strings.Builder
	fmt.Fprintf(&b, "\nKept %d dependents link(s) weave could not verify this run (left in place, not re-derived):", len(preserved))
	for _, s := range preserved {
		fmt.Fprintf(&b, "\n  - %s", s)
	}
	return b.String()
}

// rewriteAtomLinks updates the parents and/or dependents lists in an atom's
// frontmatter. Pass nil for parents to leave them untouched. The currentProject
// argument is unused at the file-rewrite layer but is kept for symmetry with
// callers that already strip project prefixes themselves.
func rewriteAtomLinks(path string, parents, dependents []string, _ string) (bool, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}

	lines := strings.Split(string(content), "\n")
	inFrontmatter := false
	frontmatterEnd := -1
	parentsLineIdx := -1
	parentsEndIdx := -1
	dependentsLineIdx := -1
	dependentsEndIdx := -1

	for i, line := range lines {
		if line == "---" {
			if !inFrontmatter && i == 0 {
				inFrontmatter = true
				continue
			}
			if inFrontmatter {
				inFrontmatter = false
				frontmatterEnd = i
				break
			}
		}
		if inFrontmatter {
			if strings.HasPrefix(line, "parents:") {
				parentsLineIdx = i
				j := i + 1
				for j < len(lines) && strings.HasPrefix(lines[j], "  -") {
					j++
				}
				parentsEndIdx = j - 1
			}
			if strings.HasPrefix(line, "dependents:") {
				dependentsLineIdx = i
				j := i + 1
				for j < len(lines) && strings.HasPrefix(lines[j], "  -") {
					j++
				}
				dependentsEndIdx = j - 1
			}
		}
	}

	if frontmatterEnd == -1 {
		return false, nil
	}

	// Update parents block if a list was provided and a parents line exists.
	if parents != nil && parentsLineIdx != -1 {
		sortedParents := append([]string(nil), parents...)
		sort.Strings(sortedParents)
		newParentsLines := renderRefBlock("parents", sortedParents)

		tmp := append([]string{}, lines[:parentsLineIdx]...)
		tmp = append(tmp, newParentsLines...)
		tmp = append(tmp, lines[parentsEndIdx+1:]...)

		diff := len(newParentsLines) - (parentsEndIdx - parentsLineIdx + 1)
		if dependentsLineIdx > parentsLineIdx {
			dependentsLineIdx += diff
			dependentsEndIdx += diff
		}
		frontmatterEnd += diff
		lines = tmp
	}

	// Always rewrite the dependents block.
	newDepsLines := renderRefBlock("dependents", dependents)
	var finalLines []string
	if dependentsLineIdx != -1 {
		finalLines = append(finalLines, lines[:dependentsLineIdx]...)
		finalLines = append(finalLines, newDepsLines...)
		finalLines = append(finalLines, lines[dependentsEndIdx+1:]...)
	} else {
		finalLines = append(finalLines, lines[:frontmatterEnd]...)
		finalLines = append(finalLines, newDepsLines...)
		finalLines = append(finalLines, lines[frontmatterEnd:]...)
	}

	newContent := strings.Join(finalLines, "\n")
	if newContent == string(content) {
		return false, nil
	}
	if err := os.WriteFile(path, []byte(newContent), 0644); err != nil {
		return false, fmt.Errorf("failed to write %s: %v", path, err)
	}
	return true, nil
}

// renderRefBlock emits a YAML list block for a frontmatter ref field.
// Each entry is wrapped in `[[…]]`. Bare ids (no brackets) are accepted and
// wrapped automatically.
func renderRefBlock(field string, refs []string) []string {
	if len(refs) == 0 {
		return []string{field + ": []"}
	}
	out := make([]string, 0, len(refs)+1)
	out = append(out, field+":")
	for _, r := range refs {
		body := strings.Trim(r, "[]")
		out = append(out, fmt.Sprintf("  - [[%s]]", body))
	}
	return out
}

