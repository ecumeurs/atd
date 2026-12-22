package atom

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"

	"atd-tools/config"
	"sort"
)

// UpdateOptions holds the parameters for updating an atom.
type UpdateOptions struct {
	FilePath       string
	SetArgs        []string
	Intent         string
	Logic          string
	Interface      string
	Expectation    string


	// Force bypasses the STABLE+BUSINESS governance guard (see ATD.md:329).
	// Required to modify an existing atom whose current on-disk status is
	// STABLE and whose layer is BUSINESS.
	Force bool
}


// Update performs the update on an atom file.
func Update(opts UpdateOptions) (string, error) {

	if opts.FilePath == "" {
		return "", fmt.Errorf("file path is required for atom updates")
	}

	intentText := resolveArg(opts.Intent)
	logicText := resolveArg(opts.Logic)
	interfaceText := resolveArg(opts.Interface)
	expectationText := resolveArg(opts.Expectation)

	// A section's new text must not itself hold one of the four headings:
	// written as it is, the line would open a second section of that name.
	rawArg := map[string]string{"--intent": opts.Intent, "--logic": opts.Logic, "--interface": opts.Interface, "--expectation": opts.Expectation}
	for flag, text := range map[string]string{"--intent": intentText, "--logic": logicText, "--interface": interfaceText, "--expectation": expectationText} {
		// "-" means the text was to come from stdin: an empty stdin is an
		// empty text, not an absent flag.
		if rawArg[flag] == "-" && strings.TrimSpace(text) == "" {
			return "", fmt.Errorf("%s was given an empty text: nothing written (a section cannot be emptied; to change part of it use --replace/--with)", flag)
		}
		for _, line := range strings.Split(text, "\n") {
			if h := reservedHeading(line); h != "" {
				return "", fmt.Errorf("the text for %s holds a line starting with '%s', which would open a second section of that name; nothing written. To change text that spans sections use --replace/--with or --edit", flag, h)
			}
		}
	}

	// Read original file
	fileExists := true
	content, err := os.ReadFile(opts.FilePath)
	if err != nil {
		if os.IsNotExist(err) {
			fileExists = false
			content = []byte("---\nid: temp\nstatus: DRAFT\n---\n\n# New Atom\n\n## INTENT\n\n## THE RULE / LOGIC\n\n## TECHNICAL INTERFACE\n\n## EXPECTATION\n")
		} else {
			return "", fmt.Errorf("error reading file: %v", err)
		}
	}
	if len(content) == 0 {
		fileExists = false
		content = []byte("---\nid: temp\nstatus: DRAFT\n---\n\n# New Atom\n\n## INTENT\n\n## THE RULE / LOGIC\n\n## TECHNICAL INTERFACE\n\n## EXPECTATION\n")
	}

	lines := strings.Split(string(content), "\n")

	// 1. Process Frontmatter
	inFrontmatter := false
	frontmatterEnd := -1
	var frontmatterLines []string

	for i, line := range lines {
		if line == "---" {
			if !inFrontmatter && i == 0 {
				inFrontmatter = true
			} else if inFrontmatter {
				inFrontmatter = false
				frontmatterEnd = i
				break
			}
		}
		if inFrontmatter && i > 0 {
			frontmatterLines = append(frontmatterLines, line)
		}
	}

	if frontmatterEnd == -1 {
		return "", fmt.Errorf("could not find valid YAML frontmatter in %s", opts.FilePath)
	}

	// Governance guard: STABLE BUSINESS atoms require heavy human sign-off to
	// modify (ATD.md:329). Only applies to existing atoms whose CURRENT
	// on-disk state is already STABLE+BUSINESS; new-file creation and
	// DRAFT/REVIEW or non-BUSINESS atoms are unaffected.
	if fileExists && !opts.Force {
		currentStatus := frontmatterValue(frontmatterLines, "status")
		currentLayer := frontmatterValue(frontmatterLines, "layer")
		if strings.EqualFold(currentStatus, "STABLE") && strings.EqualFold(currentLayer, "BUSINESS") {
			currentID := frontmatterValue(frontmatterLines, "id")
			if currentID == "" {
				currentID = strings.TrimSuffix(filepath.Base(opts.FilePath), ".atom.md")
			}
			return "", fmt.Errorf("refusing to modify STABLE BUSINESS atom '%s' without confirmation: this atom requires human sign-off (ATD.md governance). Re-run with --force (CLI) or force:true (MCP) to override.", currentID)
		}
	}

	// Update frontmatter keys
	updates := make(map[string]string)
	var newID string

	for _, setArg := range opts.SetArgs {
		parts := strings.SplitN(setArg, "=", 2)
		if len(parts) == 2 {
			key, val := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
			updates[key] = val
			if key == "id" {
				newID = val
			}
			if key == "status" && !IsKnownStatus(val) {
				return "", fmt.Errorf("invalid status %q: expected one of %s", val, strings.Join(KnownStatuses, ", "))
			}
		}
	}

	var newFrontmatter []string
	newFrontmatter = append(newFrontmatter, "---")
	
	// Enforce Naming Convention and Defaults
	atomType := updates["type"]
	if atomType == "" {
		for _, line := range frontmatterLines {
			if strings.HasPrefix(line, "type:") {
				atomType = strings.TrimSpace(strings.TrimPrefix(line, "type:"))
				break
			}
		}
	}

	if newID != "" && atomType != "" {
		prefix := strings.ToLower(atomType) + "_"
		if !strings.HasPrefix(newID, prefix) && !hasAbbreviatedTypePrefix(newID, atomType) {
			parts := strings.FieldsFunc(newID, func(r rune) bool {
				return !unicode.IsLetter(r) && !unicode.IsNumber(r)
			})
			var snake string
			for i, p := range parts {
				if i > 0 {
					snake += "_"
				}
				snake += strings.ToLower(p)
			}
			newID = prefix + snake
			updates["id"] = newID
		}
	}

	// Mandatory metadata defaults
	if updates["version"] == "" {
		hasVersion := false
		for _, line := range frontmatterLines {
			if strings.HasPrefix(line, "version:") {
				hasVersion = true
				break
			}
		}
		if !hasVersion {
			updates["version"] = "1.0"
		}
	}
	if updates["status"] == "" {
		hasStatus := false
		for _, line := range frontmatterLines {
			if strings.HasPrefix(line, "status:") {
				hasStatus = true
				break
			}
		}
		if !hasStatus {
			updates["status"] = "DRAFT"
		}
	}
	
	hasParents := false
	hasDependents := false
	for _, line := range frontmatterLines {
		if strings.HasPrefix(line, "parents:") {
			hasParents = true
		}
		if strings.HasPrefix(line, "dependents:") {
			hasDependents = true
		}
	}
	if !hasParents && updates["parents"] == "" {
		updates["parents"] = "[]"
	}
	if !hasDependents && updates["dependents"] == "" {
		updates["dependents"] = "[]"
	}

	// Replace existing keys
	matchedKeys := make(map[string]bool)
	for i := 0; i < len(frontmatterLines); i++ {
		line := frontmatterLines[i]
		updated := false
		for k, v := range updates {
			prefix := k + ":"
			if strings.HasPrefix(line, prefix) {
				if k == "parents" || k == "dependents" {
					newFrontmatter = append(newFrontmatter, FormatYAMLList(k, v))
				} else {
					newFrontmatter = append(newFrontmatter, fmt.Sprintf("%s: %s", k, v))
				}
				matchedKeys[k] = true
				updated = true

				for i+1 < len(frontmatterLines) && strings.HasPrefix(frontmatterLines[i+1], "  -") {
					i++
				}
				break
			}
		}
		if !updated {
			newFrontmatter = append(newFrontmatter, line)
		}
	}

	// Append new keys
	for k, v := range updates {
		if !matchedKeys[k] {
			if k == "parents" || k == "dependents" {
				newFrontmatter = append(newFrontmatter, FormatYAMLList(k, v))
			} else {
				newFrontmatter = append(newFrontmatter, fmt.Sprintf("%s: %s", k, v))
			}
		}
	}
	newFrontmatter = append(newFrontmatter, "---")

	// 2. Process Body Sections
	var newBody []string
	currentSection := 0 // SecNone equivalent
	// sectionFound tracks, per section id (1..4), whether a matching "## ..."
	// header was actually present in the file and rewritten with the supplied
	// text. Used below to append a fallback header for any supplied text whose
	// section is missing from the file entirely, and to gate the "updated body
	// sections" success message on real work rather than just "was a flag
	// passed" (see
	// failures/20260917_atd_update_expectation_no_ops_when_section_header_missing.md).
	var sectionFound [5]bool

	isTargetHeader := func(line string) int {
		if strings.HasPrefix(line, "## INTENT") { return 1 }
		if strings.HasPrefix(line, "## THE RULE / LOGIC") { return 2 }
		if strings.HasPrefix(line, "## TECHNICAL INTERFACE") { return 3 }
		if strings.HasPrefix(line, "## EXPECTATION") { return 4 }
		return 0
	}

	for i := frontmatterEnd + 1; i < len(lines); i++ {
		line := lines[i]
		if sec := isTargetHeader(line); sec != 0 {
			currentSection = sec
			newBody = append(newBody, line)
			switch sec {
			case 1: if intentText != "" { newBody = append(newBody, strings.TrimSpace(intentText), ""); sectionFound[1] = true }
			case 2: if logicText != "" { newBody = append(newBody, strings.TrimSpace(logicText), ""); sectionFound[2] = true }
			case 3: if interfaceText != "" { newBody = append(newBody, strings.TrimSpace(interfaceText), ""); sectionFound[3] = true }
			case 4: if expectationText != "" { newBody = append(newBody, strings.TrimSpace(expectationText), ""); sectionFound[4] = true }
			}
			continue
		} else if strings.HasPrefix(line, "## ") {
			currentSection = 0
		}

		skipLine := false
		switch currentSection {
		case 1: if intentText != "" { skipLine = true }
		case 2: if logicText != "" { skipLine = true }
		case 3: if interfaceText != "" { skipLine = true }
		case 4: if expectationText != "" { skipLine = true }
		}

		if !skipLine {
			if len(newBody) > 0 && newBody[len(newBody)-1] == "" && line == "" && currentSection != 0 {
				continue
			}
			newBody = append(newBody, line)
		}
	}

	// Fallback: a section whose text was supplied but had no matching header
	// anywhere in the file gets a brand-new "## HEADER" appended with the
	// text, instead of silently no-opping.
	sectionHeaders := map[int]string{
		1: "## INTENT",
		2: "## THE RULE / LOGIC",
		3: "## TECHNICAL INTERFACE",
		4: "## EXPECTATION",
	}
	appendMissingSection := func(sec int, text string) {
		if text == "" || sectionFound[sec] {
			return
		}
		if len(newBody) > 0 && newBody[len(newBody)-1] != "" {
			newBody = append(newBody, "")
		}
		newBody = append(newBody, sectionHeaders[sec], strings.TrimSpace(text), "")
		sectionFound[sec] = true
	}
	appendMissingSection(1, intentText)
	appendMissingSection(2, logicText)
	appendMissingSection(3, interfaceText)
	appendMissingSection(4, expectationText)

	// 3. Keep the H1 title in sync with human_name.
	// The blank-file template seeds "# New Atom" as a placeholder; without this
	// every atom created through Update kept that placeholder forever. The
	// project convention (see BuildContent/BuildParentContent) is H1 == human_name.
	newBody = syncTitle(newBody, syncTitleOptions{
		isNewFile:    !fileExists,
		oldHumanName: unquoteYAML(frontmatterValue(frontmatterLines, "human_name")),
		newHumanName: unquoteYAML(updates["human_name"]),
		fallbackID:   finalAtomID(newID, frontmatterLines, opts.FilePath),
	})

	finalOutput := strings.Join(append(newFrontmatter, newBody...), "\n")
	targetPath := opts.FilePath

	if newID != "" {
		dir := filepath.Dir(opts.FilePath)
		targetPath = filepath.Join(dir, fmt.Sprintf("%s.atom.md", newID))
	}

	if err := os.WriteFile(targetPath, []byte(finalOutput), 0644); err != nil {
		return "", fmt.Errorf("error writing file %s: %v", targetPath, err)
	}

	renamed := false
	if targetPath != opts.FilePath {
		os.Remove(opts.FilePath)
		renamed = true
	}

	// Resolve the id this write actually produced, independent of whether the
	// caller passed --set id=...: an update to an existing atom that doesn't
	// touch id must still report the id it's operating on, and a freshly
	// created atom must never fall back to the "temp" placeholder id from the
	// default template.
	finalID := finalAtomID(newID, frontmatterLines, targetPath)

	action := "Updated"
	if !fileExists {
		action = "Created"
	}
	logMsg := fmt.Sprintf("%s atom id=%s (%s)", action, finalID, filepath.Base(targetPath))
	if len(updates) > 0 { logMsg += fmt.Sprintf(" | set: %d keys", len(updates)) }
	if sectionFound[1] || sectionFound[2] || sectionFound[3] || sectionFound[4] {
		logMsg += " | updated body sections"
	}
	if renamed { logMsg += fmt.Sprintf(" | renamed from %s", filepath.Base(opts.FilePath)) }
	config.Log("atd-update", logMsg)

	if renamed && newID != "" {
		var oldID string
		for _, line := range frontmatterLines {
			if strings.HasPrefix(line, "id:") {
				oldID = strings.TrimSpace(strings.TrimPrefix(line, "id:"))
				break
			}
		}
		if oldID != "" && oldID != newID {
			docsPath := config.DocsDir()
			numUpdates := UpdateLinks(docsPath, oldID, newID)
			logMsg += fmt.Sprintf(" | Propagated ID change [[%s]] -> [[%s]] across %d files", oldID, newID, numUpdates)
		}
	}

	for _, text := range []string{intentText, logicText, interfaceText, expectationText} {
		if n := otherHeadings(text); n > 0 {
			logMsg += "\n" + otherHeadingNote
			break
		}
	}
	return "Success: " + logMsg, nil
}


// hasAbbreviatedTypePrefix reports whether id's leading snake_case segment
// looks like an intentional (if abbreviated) type prefix for atomType — e.g.
// "mech" for MECHANIC, "req" for REQUIREMENT, "uc"/"us" for USER_STORY. This
// is a loose, case-insensitive check: the segment must be non-empty and the
// full lowercased type name must start with it. When true, Update must leave
// the id as given rather than prepending the full type prefix on top of it,
// which would otherwise double-prefix ids like "mech_economy_purge" into
// "mechanic_mech_economy_purge" (see
// failures/20260917_atd_update_double_prefixes_id_that_already_starts_with_type_abbreviation.md).
func hasAbbreviatedTypePrefix(id, atomType string) bool {
	segment, _, found := strings.Cut(id, "_")
	if !found || segment == "" {
		return false
	}
	return strings.HasPrefix(strings.ToLower(atomType), strings.ToLower(segment))
}

// frontmatterValue returns the trimmed value for a given top-level frontmatter
// key (e.g. "status", "layer", "id") as found in the raw frontmatter lines,
// or "" if the key is not present.
func frontmatterValue(frontmatterLines []string, key string) string {
	prefix := key + ":"
	for _, line := range frontmatterLines {
		if strings.HasPrefix(line, prefix) {
			return strings.TrimSpace(strings.TrimPrefix(line, prefix))
		}
	}
	return ""
}

func resolveArg(arg string) string {
	if arg == "-" {
		bytes, _ := io.ReadAll(os.Stdin)
		return string(bytes)
	}
	return strings.ReplaceAll(arg, "\\n", "\n")
}

// UpdateLinks propagates ID changes across the project.
func UpdateLinks(docsPath, oldID, newID string) int {
	updatedCount := 0
	oldLink := fmt.Sprintf("[[%s]]", oldID)
	newLink := fmt.Sprintf("[[%s]]", newID)
	escapedOld := regexp.QuoteMeta(oldID)
	re := regexp.MustCompile(`\[\[` + escapedOld + `\]\]`)

	replaceInFile := func(path string) {
		content, readErr := os.ReadFile(path)
		if readErr != nil { return }
		strContent := string(content)
		if strings.Contains(strContent, oldLink) || re.MatchString(strContent) {
			newContent := strings.ReplaceAll(strContent, oldLink, newLink)
			newContent = re.ReplaceAllString(newContent, newLink)
			if newContent != strContent {
				os.WriteFile(path, []byte(newContent), 0644)
				updatedCount++
			}
		}
	}

	filepath.Walk(docsPath, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".atom.md") { return nil }
		replaceInFile(path)
		return nil
	})

	// P-1 scope guard (test_atd_07_26.md §2.1/§3.6): the second walk below
	// propagates a rename across *source files*, trusting config.ProjectRoot()
	// blindly used to let a rename in project X rewrite files anywhere the
	// process cwd happened to resolve to (incident I-1: a leaked, cwd-fallback
	// config caused UpdateLinks to rewrite the test suite's own source). Two
	// independent checks must both pass before the source walk runs:
	//
	//  1. The active config must not be fallback-anchored (no real .atd found;
	//     ProjectRoot() is just the process cwd, which for a `go test` binary
	//     is the package source directory).
	//  2. docsPath (the scope this rename was actually asked to operate on)
	//     must resolve inside ProjectRoot() — a rename in project X must never
	//     rewrite files outside X.
	projectRoot := config.ProjectRoot()
	if projectRoot != "" {
		if config.LoadedFromFallback() {
			fmt.Fprintf(os.Stderr, "atd: refusing source-file rename propagation for [[%s]] -> [[%s]]: active config is cwd-fallback-anchored (no .atd found), not a genuine project root; skipping to avoid rewriting unrelated files\n", oldID, newID)
		} else if !pathInside(docsPath, projectRoot) {
			fmt.Fprintf(os.Stderr, "atd: skipping source-file rename propagation for [[%s]] -> [[%s]]: docs path %q is outside project root %q\n", oldID, newID, docsPath, projectRoot)
		} else {
			filepath.Walk(projectRoot, func(path string, info os.FileInfo, err error) error {
				if err != nil { return nil }
				relPath, _ := filepath.Rel(projectRoot, path)
				if strings.HasPrefix(relPath, ".git") || strings.HasPrefix(relPath, ".atd") {
					if info.IsDir() { return filepath.SkipDir }
					return nil
				}
				// P-2: fixture literals in tests and testdata are not real
				// spec-links; never propagate renames into them.
				if info.IsDir() {
					if info.Name() == "testdata" { return filepath.SkipDir }
					return nil
				}
				if strings.HasSuffix(path, "_test.go") { return nil }
				if strings.HasSuffix(path, ".atom.md") { return nil }
				ext := filepath.Ext(path)
				switch ext {
				case ".go", ".py", ".js", ".ts", ".tsx", ".jsx", ".rs", ".rb", ".java",
					".c", ".cpp", ".h", ".hpp", ".cs", ".sh", ".yaml", ".yml", ".toml", ".md":
					replaceInFile(path)
				}
				return nil
			})
		}
	}
	return updatedCount
}

// pathInside reports whether target resolves to projectRoot itself or to a
// path nested inside it, using absolute, cleaned paths for the comparison.
func pathInside(target, projectRoot string) bool {
	absTarget, errT := filepath.Abs(target)
	absRoot, errR := filepath.Abs(projectRoot)
	if errT != nil || errR != nil {
		return false
	}
	rel, err := filepath.Rel(absRoot, absTarget)
	if err != nil {
		return false
	}
	if rel == "." {
		return true
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// FormatYAMLList formats a YAML list for frontmatter.
func FormatYAMLList(key, val string) string {
	val = strings.TrimSpace(val)
	if val == "" || val == "[]" {
		return fmt.Sprintf("%s: []", key)
	}

	var items []string
	if strings.Contains(val, "\n") {
		items = strings.Split(val, "\n")
	} else {
		val = strings.Trim(val, "[] ")
		items = strings.Split(val, ",")
	}

	var processed []string
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item == "" || item == "-" {
			continue
		}
		item = strings.Trim(item, "[]- ")
		if item == "" {
			continue
		}
		processed = append(processed, item)
	}
	sort.Strings(processed)

	var result strings.Builder
	result.WriteString(fmt.Sprintf("%s:", key))
	for _, item := range processed {
		result.WriteString(fmt.Sprintf("\n  - [[%s]]", item))
	}
	return result.String()
}

// syncTitleOptions carries the inputs syncTitle needs to decide whether — and
// to what — the body's H1 should be rewritten.
type syncTitleOptions struct {
	isNewFile    bool
	oldHumanName string
	newHumanName string
	fallbackID   string
}

// titlePlaceholder is the H1 seeded into a freshly created atom by the blank
// template. It must never survive a write that knows the atom's real name.
const titlePlaceholder = "New Atom"

// syncTitle rewrites the body's first H1 so it matches the atom's human_name.
//
// It deliberately does NOT clobber a hand-written title that diverges from
// human_name on an existing atom: the H1 is rewritten only when the file is
// newly created, when it still holds the "New Atom" placeholder, or when this
// update changes human_name and the current H1 still matched the old one.
func syncTitle(body []string, opts syncTitleOptions) []string {
	idx := -1
	for i, line := range body {
		if strings.HasPrefix(line, "# ") {
			idx = i
			break
		}
	}
	if idx == -1 {
		return body
	}
	current := strings.TrimSpace(strings.TrimPrefix(body[idx], "# "))

	title := opts.newHumanName
	if title == "" {
		title = opts.oldHumanName
	}
	if title == "" {
		title = humanizeID(opts.fallbackID)
	}
	if title == "" {
		return body
	}

	renameTracksHumanName := opts.newHumanName != "" && opts.oldHumanName != "" &&
		current == opts.oldHumanName
	if !opts.isNewFile && current != titlePlaceholder && !renameTracksHumanName {
		return body
	}

	body[idx] = "# " + title
	return body
}

// humanizeID turns an atom id into a readable title ("mechanic_atd_weave" ->
// "Mechanic Atd Weave"). Used only when no human_name is available at all.
func humanizeID(id string) string {
	fields := strings.FieldsFunc(id, func(r rune) bool { return r == '_' || r == '-' })
	for i, f := range fields {
		r := []rune(f)
		r[0] = unicode.ToUpper(r[0])
		fields[i] = string(r)
	}
	return strings.Join(fields, " ")
}

// unquoteYAML strips the surrounding quotes YAML scalar values may carry
// (human_name is commonly written as `human_name: "MCP Tool: atd_trace"`).
func unquoteYAML(v string) string {
	v = strings.TrimSpace(v)
	if len(v) >= 2 {
		if (v[0] == '"' && v[len(v)-1] == '"') || (v[0] == '\'' && v[len(v)-1] == '\'') {
			return v[1 : len(v)-1]
		}
	}
	return v
}

// finalAtomID resolves the id a write actually produces, independent of
// whether the caller passed --set id=...: it prefers the new id, falls back to
// the id already on disk, and finally to the file's basename — never the
// "temp" placeholder from the blank template.
func finalAtomID(newID string, frontmatterLines []string, filePath string) string {
	id := newID
	if id == "" {
		id = frontmatterValue(frontmatterLines, "id")
	}
	if id == "" || id == "temp" {
		id = strings.TrimSuffix(filepath.Base(filePath), ".atom.md")
	}
	return id
}
