package atom

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"
)

func stripQuotes(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		return s[1 : len(s)-1]
	}
	if len(s) >= 2 && s[0] == '\'' && s[len(s)-1] == '\'' {
		return s[1 : len(s)-1]
	}
	return s
}

// IsGovernanceType reports whether an atom's type field designates it a
// governance atom (CONTRACT/VISION, ATD.md §1.4). Governance atoms sit
// outside the ancestry graph: they declare no parents/dependents of their
// own and no atom may name one in either link field. `atd lint` reports a
// violation, `atd weave` strips it — both consult this one predicate.
// @spec-link [[rule_atd_governance_graph_isolation]]
func IsGovernanceType(t string) bool {
	switch strings.ToUpper(strings.TrimSpace(t)) {
	case "CONTRACT", "VISION":
		return true
	}
	return false
}

// BareAtomID strips a leading "project:" cross-project disambiguation prefix
// and any surrounding [[…]] brackets from a reference, leaving the bare atom
// id for comparison against a same-project id set.
// @spec-link [[rule_atd_governance_graph_isolation]]
func BareAtomID(ref string) string {
	r := strings.TrimSpace(strings.Trim(strings.TrimSpace(ref), "[]"))
	if idx := strings.Index(r, ":"); idx >= 0 {
		return r[idx+1:]
	}
	return r
}

// AtomData holds parsed atom metadata and content sections.
// @spec-link [[rule_atd_atom_overrides]]
type AtomData struct {
	ID          string   `json:"id"`
	HumanName   string   `json:"human_name"`
	Type        string   `json:"type"`
	Status      string   `json:"status"`
	// SupersededBy names the atom that replaces a DEPRECATED one (optional).
	SupersededBy string  `json:"superseded_by,omitempty"`
	Priority    string   `json:"priority"`
	Layer       string   `json:"layer"`
	Tags        []string `json:"tags"`
	Version     string   `json:"version"`
	Parents     []string `json:"parents"`
	Dependents  []string `json:"dependents"`
	Intent      string   `json:"intent"`      // Content of ## INTENT section
	Logic       string   `json:"logic"`       // Content of ## THE RULE / LOGIC section
	Interface   string   `json:"interface"`   // Content of ## TECHNICAL INTERFACE section
	Expectation string   `json:"expectation"` // Content of ## EXPECTATION section
	FilePath    string   `json:"filepath"`    // Original file path
	Implementations []string `json:"linked_codes"` // Linked source files
	HasTests    bool              `json:"has_tests"`    // Detection of @test-link tags
	Metadata    map[string]string `json:"metadata"`     // NEW: For project tagging
	Bloating    string            `json:"bloating"`     // NEW: on/off (default on)
	HeatMap     string            `json:"heatmap"`      // NEW: all/no_dep/no_code/none (default all)
}

// GetProject returns the project name from metadata if present.
func (a *AtomData) GetProject() string {
	if a.Metadata != nil {
		return a.Metadata["project"]
	}
	return ""
}

// Parse reads a full .atom.md file and returns all metadata + content sections.
func Parse(path string) (AtomData, error) {
	f, err := os.Open(path)
	if err != nil {
		return AtomData{}, err
	}
	defer f.Close()

	var data AtomData
	data.FilePath = path
	scanner := bufio.NewScanner(f)
	mode := "header"
	inParents := false
	inDependents := false

	for scanner.Scan() {
		line := scanner.Text()

		// Metadata parsing
		if mode == "header" {
			trimmed := strings.TrimSpace(line)
			if trimmed == "---" {
				// We don't change mode here, just skip delimiters
				continue
			}

			if strings.HasPrefix(line, "id:") {
				data.ID = stripQuotes(strings.TrimPrefix(line, "id:"))
				inParents = false
				continue
			}
			if strings.HasPrefix(line, "human_name:") {
				data.HumanName = stripQuotes(strings.TrimPrefix(line, "human_name:"))
				inParents = false
				continue
			}
			if strings.HasPrefix(line, "type:") {
				data.Type = stripQuotes(strings.TrimPrefix(line, "type:"))
				inParents = false
				continue
			}
			if strings.HasPrefix(line, "layer:") {
				data.Layer = stripQuotes(strings.TrimPrefix(line, "layer:"))
				inParents = false
				continue
			}
			if strings.HasPrefix(line, "version:") {
				data.Version = stripQuotes(strings.TrimPrefix(line, "version:"))
				inParents = false
				continue
			}
			if strings.HasPrefix(line, "status:") {
				data.Status = stripQuotes(strings.TrimPrefix(line, "status:"))
				inParents = false
				continue
			}
			if strings.HasPrefix(line, "superseded_by:") {
				data.SupersededBy = strings.TrimSpace(strings.Trim(stripQuotes(strings.TrimPrefix(line, "superseded_by:")), "[]"))
				inParents = false
				inDependents = false
				continue
			}
			if strings.HasPrefix(line, "priority:") {
				data.Priority = stripQuotes(strings.TrimPrefix(line, "priority:"))
				inParents = false
				continue
			}
			if strings.HasPrefix(line, "bloating:") {
				data.Bloating = stripQuotes(strings.TrimPrefix(line, "bloating:"))
				inParents = false
				continue
			}
			if strings.HasPrefix(line, "heatmap:") {
				data.HeatMap = stripQuotes(strings.TrimPrefix(line, "heatmap:"))
				inParents = false
				continue
			}
			if strings.HasPrefix(line, "tags:") {
				tagsStr := strings.TrimSpace(strings.TrimPrefix(line, "tags:"))
				tagsStr = strings.Trim(tagsStr, "[]")
				for _, t := range strings.Split(tagsStr, ",") {
					if tt := strings.TrimSpace(t); tt != "" {
						data.Tags = append(data.Tags, tt)
					}
				}
				inParents = false
				continue
			}
			if strings.HasPrefix(line, "parents:") {
				inParents = true
				inDependents = false
				inline := strings.TrimSpace(strings.TrimPrefix(line, "parents:"))
				if inline != "" && inline != "[]" {
					inline = strings.ReplaceAll(inline, "[", "")
					inline = strings.ReplaceAll(inline, "]", "")
					inline = strings.ReplaceAll(inline, "\"", "")
					for _, p := range strings.Split(inline, ",") {
						if t := strings.TrimSpace(p); t != "" {
							data.Parents = append(data.Parents, t)
						}
					}
				}
				continue
			}
			if strings.HasPrefix(line, "dependents:") {
				inParents = false
				inDependents = true
				inline := strings.TrimSpace(strings.TrimPrefix(line, "dependents:"))
				if inline != "" && inline != "[]" {
					inline = strings.ReplaceAll(inline, "[", "")
					inline = strings.ReplaceAll(inline, "]", "")
					inline = strings.ReplaceAll(inline, "\"", "")
					for _, d := range strings.Split(inline, ",") {
						if t := strings.TrimSpace(d); t != "" {
							data.Dependents = append(data.Dependents, t)
						}
					}
				}
				continue
			}
			if inParents || inDependents {
				trimmedLine := strings.TrimSpace(line)
				if strings.HasPrefix(trimmedLine, "- ") {
					entry := strings.TrimPrefix(trimmedLine, "- ")
					entry = strings.ReplaceAll(entry, "[", "")
					entry = strings.ReplaceAll(entry, "]", "")
					entry = strings.ReplaceAll(entry, "\"", "")
					if t := strings.TrimSpace(entry); t != "" {
						if inParents {
							data.Parents = append(data.Parents, t)
						} else {
							data.Dependents = append(data.Dependents, t)
						}
					}
					continue
				}
				inParents = false
				inDependents = false
			}

			// If we hit a header, switch to section parsing
			if strings.HasPrefix(line, "##") {
				mode = "sections"
			}
		}

		// Section parsing
		if mode == "sections" || mode == "intent" || mode == "logic" || mode == "interface" || mode == "expectation" {
			if strings.HasPrefix(line, "## INTENT") {
				mode = "intent"
				continue
			}
			if strings.HasPrefix(line, "## THE RULE") || strings.HasPrefix(line, "## LOGIC") {
				mode = "logic"
				continue
			}
			if strings.HasPrefix(line, "## TECHNICAL INTERFACE") {
				mode = "interface"
				continue
			}
			if strings.HasPrefix(line, "## EXPECTATION") {
				mode = "expectation"
				continue
			}
			// Only an H2 ("## ") starts a new section. H3+ subheadings ("### Description",
			// "### Input Schema", …) are content WITHIN the current section — matching them
			// here would silently drop everything after the first subheading, which is why
			// atoms using ### subsections previously parsed with empty INTERFACE/EXPECTATION.
			if strings.HasPrefix(line, "## ") {
				mode = "sections" // some other section
				continue
			}

			switch mode {
			case "intent":
				data.Intent += line + "\n"
			case "logic":
				data.Logic += line + "\n"
			case "interface":
				data.Interface += line + "\n"
			case "expectation":
				data.Expectation += line + "\n"
			}
		}
	}
	data.Intent = strings.TrimSpace(data.Intent)
	data.Logic = strings.TrimSpace(data.Logic)
	data.Interface = strings.TrimSpace(data.Interface)
	data.Expectation = strings.TrimSpace(data.Expectation)

	if data.Bloating == "" {
		data.Bloating = "on"
	}
	if data.HeatMap == "" {
		data.HeatMap = "all"
	}

	return data, scanner.Err()
}

// ParseMeta reads only the YAML frontmatter (fast, no body parsing).
func ParseMeta(path string) (id, humanName, atomType string, err error) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "id:") {
			id = stripQuotes(strings.TrimPrefix(line, "id:"))
		} else if strings.HasPrefix(line, "human_name:") {
			humanName = stripQuotes(strings.TrimPrefix(line, "human_name:"))
		} else if strings.HasPrefix(line, "type:") {
			atomType = stripQuotes(strings.TrimPrefix(line, "type:"))
		}
		if id != "" && humanName != "" && atomType != "" {
			break
		}
	}
	return
}

// BuildContent generates a complete .atom.md file from an AtomData struct.
func BuildContent(a AtomData) string {
	// The non-empty branch starts with a newline so the list begins on its
	// own line (matching FormatYAMLList's style in update.go). Without it,
	// the outer template's "parents: %s" placed the FIRST "  - [[id]]"
	// entry on the same line as the "parents:" key; Parse's inline-list
	// branch stripped the "[[..]]" brackets but not a leading "- ", so the
	// first parent round-tripped as "- <id>" instead of "<id>" — corrupting
	// every child atom's first (and often only) parent link, e.g. `atd
	// fix`'s split-atom path (cmd/atd/cmd/fix.go), which always sets
	// exactly one parent via BuildContent.
	var parentsStr strings.Builder
	if len(a.Parents) == 0 {
		parentsStr.WriteString(" []")
	} else {
		sort.Strings(a.Parents)
		parentsStr.WriteString("\n")
		for _, p := range a.Parents {
			parentsStr.WriteString(fmt.Sprintf("  - [[%s]]\n", p))
		}
	}

	return fmt.Sprintf(`---
id: %s
human_name: %s
type: %s
layer: %s
version: %s
status: %s
priority: %s
bloating: %s
heatmap: %s
tags: []
parents: %s
dependents: []
---

# %s

## INTENT
%s

## THE RULE / LOGIC
%s

## TECHNICAL INTERFACE (The Bridge)
- **Code Tag:** `+"`"+`@spec-link [[%s]]`+"`"+`

## EXPECTATION
%s
`, a.ID, a.HumanName, a.Type, a.Layer, a.Version, a.Status, a.Priority, a.Bloating, a.HeatMap, strings.TrimRight(parentsStr.String(), "\n"), a.HumanName, a.Intent, a.Logic, a.ID, a.Expectation)
}

// BuildParentContent generates a MODULE parent .atom.md.
func BuildParentContent(id, humanName, intent, logic string) string {
	return fmt.Sprintf(`---
id: %s
human_name: %s
type: MODULE
version: 1.0
status: STABLE
priority: CORE
tags: []
parents: []
dependents: []
---

# %s

## INTENT
%s

## THE RULE / LOGIC
%s

## TECHNICAL INTERFACE (The Bridge)
- **Code Tag:** `+"`"+`@spec-link [[%s]]`+"`"+`
`, id, humanName, humanName, intent, logic, id)
}
