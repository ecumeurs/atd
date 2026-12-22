package atom

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"atd-tools/config"
)

// Edit replaces one exact passage of an atom's body.
type Edit struct {
	Old string
	New string
	// All replaces every occurrence instead of requiring exactly one.
	All bool
}

// ParseEditScript reads edits written as blocks of literal text:
//
//	@@@ old
//	the exact text as it is in the atom
//	@@@ new
//	its replacement
//
// "@@@ old all" replaces every occurrence. The text of a block is taken as
// it is, every character: nothing is unescaped or expanded. The line break
// before the next marker (or the end of the script) is not part of it.
func ParseEditScript(script string) ([]Edit, error) {
	var edits []Edit
	var cur *Edit
	var buf []string
	state := ""
	flush := func() {
		text := strings.Join(buf, "\n")
		switch state {
		case "old":
			cur.Old = text
		case "new":
			cur.New = text
			edits = append(edits, *cur)
			cur = nil
		}
		buf = nil
	}
	lines := strings.Split(strings.ReplaceAll(script, "\r\n", "\n"), "\n")
	if n := len(lines); n > 0 && lines[n-1] == "" {
		lines = lines[:n-1]
	}
	for i, line := range lines {
		marker := strings.TrimRight(line, " \t")
		switch marker {
		case "@@@ old", "@@@ old all":
			if state == "old" {
				return nil, fmt.Errorf("edit script line %d: '@@@ old' follows another '@@@ old' with no '@@@ new' between them", i+1)
			}
			flush()
			cur = &Edit{All: marker == "@@@ old all"}
			state = "old"
		case "@@@ new":
			if state != "old" {
				return nil, fmt.Errorf("edit script line %d: '@@@ new' without an '@@@ old' block before it", i+1)
			}
			flush()
			state = "new"
		default:
			if state == "" {
				if strings.TrimSpace(line) == "" {
					continue
				}
				return nil, fmt.Errorf("edit script line %d: text before the first '@@@ old' marker", i+1)
			}
			buf = append(buf, line)
		}
	}
	if state == "old" {
		return nil, fmt.Errorf("edit script: the last '@@@ old' block has no '@@@ new' block")
	}
	flush()
	if len(edits) == 0 {
		return nil, fmt.Errorf("edit script holds no '@@@ old' / '@@@ new' block")
	}
	return edits, nil
}

// Change is one replacement that was made, for showing to the caller.
type Change struct {
	Line    int    // line of the atom where the passage starts (1-based)
	Section string // heading the passage is under, "" above the first
	// OldLines and NewLines are the whole lines the passage touches,
	// before and after.
	OldLines []string
	NewLines []string
}

var reservedHeadings = []string{"## INTENT", "## THE RULE", "## LOGIC", "## TECHNICAL INTERFACE", "## EXPECTATION"}

func reservedHeading(line string) string {
	for _, h := range reservedHeadings {
		if strings.HasPrefix(line, h) {
			return h
		}
	}
	return ""
}

// bodyStart returns the offset of the first byte after the frontmatter's
// closing "---" line, or -1 when the content has no frontmatter.
func bodyStart(content string) int {
	if !strings.HasPrefix(content, "---\n") && !strings.HasPrefix(content, "---\r\n") {
		return -1
	}
	off := strings.IndexByte(content, '\n') + 1
	for off < len(content) {
		end := strings.IndexByte(content[off:], '\n')
		line := content[off:]
		next := len(content)
		if end >= 0 {
			line = content[off : off+end]
			next = off + end + 1
		}
		if strings.TrimRight(line, "\r") == "---" {
			return next
		}
		off = next
	}
	return -1
}

func lineOf(content string, off int) int { return strings.Count(content[:off], "\n") + 1 }

// ApplyEdits replaces exact passages in the body of an atom. Every edit is
// checked against the content as given, before anything is replaced: each
// passage must occur exactly once in the body (unless All), passages must
// not overlap, and the result must keep the atom's four sections as they
// were. If any check fails the error says which passage, shows the closest
// text, and nothing is returned. Bytes outside the replaced passages are
// returned untouched.
//
// @spec-link [[service_atd_update_passages]]
// @spec-link [[rule_atd_update_passage_must_match_once]]
func ApplyEdits(content string, edits []Edit) (string, []Change, error) {
	start := bodyStart(content)
	if start < 0 {
		return "", nil, fmt.Errorf("no YAML frontmatter found: not an atom file")
	}
	crlf := strings.Contains(content, "\r\n")
	type span struct {
		from, to int
		new      string
		edit     int
	}
	var spans []span
	var problems []string
	for i, e := range edits {
		label := fmt.Sprintf("passage %d of %d", i+1, len(edits))
		old, repl := e.Old, e.New
		if crlf && !strings.Contains(old, "\r\n") {
			old = strings.ReplaceAll(old, "\n", "\r\n")
			repl = strings.ReplaceAll(strings.ReplaceAll(repl, "\r\n", "\n"), "\n", "\r\n")
		}
		if old == "" {
			problems = append(problems, label+": the text to replace is empty")
			continue
		}
		if old == repl {
			problems = append(problems, label+": the replacement is identical to the text it replaces")
			continue
		}
		var found []int
		for off := start; ; {
			k := strings.Index(content[off:], old)
			if k < 0 {
				break
			}
			found = append(found, off+k)
			off += k + len(old)
		}
		switch {
		case len(found) == 0:
			problems = append(problems, label+" not found.\n"+closestText(content, start, e.Old))
		case len(found) > 1 && !e.All:
			var where []string
			for _, off := range found {
				where = append(where, fmt.Sprintf("    line %d: %s", lineOf(content, off), strings.TrimSpace(wholeLines(content, off, off+len(old))[0])))
			}
			problems = append(problems, fmt.Sprintf("%s appears %d times; add surrounding text until it names one place (or use '@@@ old all' to replace every one):\n%s",
				label, len(found), strings.Join(where, "\n")))
		default:
			for _, off := range found {
				spans = append(spans, span{off, off + len(old), repl, i})
			}
		}
	}
	sort.Slice(spans, func(i, j int) bool { return spans[i].from < spans[j].from })
	for i := 1; i < len(spans); i++ {
		if spans[i].from < spans[i-1].to {
			problems = append(problems, fmt.Sprintf("passage %d and passage %d overlap at line %d; merge them into one",
				spans[i-1].edit+1, spans[i].edit+1, lineOf(content, spans[i].from)))
		}
	}
	if len(problems) > 0 {
		return "", nil, fmt.Errorf("%s", strings.Join(problems, "\n"))
	}

	var out strings.Builder
	var changes []Change
	var newAt [][2]int // where each replacement landed in the result
	prev := 0
	for _, s := range spans {
		out.WriteString(content[prev:s.from])
		newAt = append(newAt, [2]int{out.Len(), out.Len() + len(s.new)})
		out.WriteString(s.new)
		prev = s.to
		changes = append(changes, Change{
			Line:     lineOf(content, s.from),
			Section:  sectionAt(content, s.from),
			OldLines: wholeLines(content, s.from, s.to),
		})
	}
	out.WriteString(content[prev:])
	result := out.String()
	for i := range changes {
		changes[i].NewLines = wholeLines(result, newAt[i][0], newAt[i][1])
	}

	// The four sections must come out as they went in: a replacement that
	// writes a line starting with one of their headings would open a second
	// section of that name, and one that swallows a heading would merge two.
	before, after := headingCounts(content[start:]), headingCounts(result[start:])
	for _, h := range reservedHeadings {
		if after[h] > before[h] {
			return "", nil, fmt.Errorf("the replacement would add a line starting with '%s', which opens a second section of that name; nothing written. Indent the line or reword it", h)
		}
		if after[h] < before[h] {
			return "", nil, fmt.Errorf("the replacement would remove the '%s' heading; nothing written", h)
		}
	}
	return result, changes, nil
}

// otherHeadingNote is shown when a write puts a level-two heading that is
// not one of the four inside an atom: the text is written as given, but
// atd reads such a line as the start of another section.
const otherHeadingNote = "Note: the text now holds a line starting with '## ' that is not one of the four section headings. It is written as given, but atd reads it as the start of another section: what follows it, up to the next of the four headings, is no longer read as part of the section above. Use '### ' for a sub-heading."

// otherHeadings counts the lines that start a level-two heading other than
// the four reserved ones.
func otherHeadings(text string) int {
	n := 0
	for _, l := range strings.Split(text, "\n") {
		if strings.HasPrefix(l, "## ") && reservedHeading(l) == "" {
			n++
		}
	}
	return n
}

func headingCounts(body string) map[string]int {
	counts := map[string]int{}
	for _, l := range strings.Split(body, "\n") {
		if h := reservedHeading(l); h != "" {
			counts[h]++
		}
	}
	return counts
}

// wholeLines returns the complete lines that the byte range [from, to) of
// content touches.
func wholeLines(content string, from, to int) []string {
	a := strings.LastIndexByte(content[:from], '\n') + 1
	b := to
	if to > from && content[to-1] == '\n' {
		b = to - 1
	} else if k := strings.IndexByte(content[to:], '\n'); k >= 0 {
		b = to + k
	} else {
		b = len(content)
	}
	if b < a {
		b = a
	}
	lines := strings.Split(content[a:b], "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], "\r")
	}
	return lines
}

func sectionAt(content string, off int) string {
	lines := strings.Split(content[:off], "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.HasPrefix(lines[i], "## ") {
			return strings.TrimRight(lines[i], "\r")
		}
	}
	return ""
}

// closestText describes, for a passage that is not in the atom, the text of
// the atom that is nearest to it, so that the caller can correct the
// passage without reading the file again.
func closestText(content string, start int, old string) string {
	body := content[start:]
	firstLine := lineOf(content, start)
	bodyLines := strings.Split(body, "\n")
	fm := content[:start]
	if strings.Contains(fm, old) {
		return fmt.Sprintf("    it is in the frontmatter (line %d); frontmatter is changed with --set key=value", lineOf(content, strings.Index(fm, old)))
	}

	// Same words, different spacing or line breaks?
	squash := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	want := squash(old)
	if want != "" {
		for i := range bodyLines {
			acc := ""
			for j := i; j < len(bodyLines) && j < i+strings.Count(old, "\n")+8; j++ {
				acc = squash(acc + " " + bodyLines[j])
				if strings.Contains(acc, want) {
					if strings.Contains(squash(strings.Join(bodyLines[i+1:j+1], " ")), want) {
						break // a later start gives a tighter window
					}
					return fmt.Sprintf("    the same words are at lines %d-%d with different spacing or line breaks. The atom has:\n%s",
						firstLine+i, firstLine+j, numbered(bodyLines[i:j+1], firstLine+i))
				}
			}
		}
	}

	// Otherwise: the lines most like the passage's most telling line.
	oldLines := strings.Split(old, "\n")
	anchor, anchorIdx := "", 0
	for i, l := range oldLines {
		if len(strings.TrimSpace(l)) > len(anchor) {
			anchor, anchorIdx = strings.TrimSpace(l), i
		}
	}
	best, bestScore := -1, 0.0
	for i, l := range bodyLines {
		if s := similarity(anchor, strings.TrimSpace(l)); s > bestScore {
			best, bestScore = i, s
		}
	}
	if best < 0 || bestScore < 0.3 {
		return "    nothing in the atom resembles it"
	}
	from := max(best-anchorIdx, 0)
	to := min(from+len(oldLines), len(bodyLines))
	if to <= best {
		to = best + 1
	}
	msg := fmt.Sprintf("    closest text in the atom (lines %d-%d):\n%s", firstLine+from, firstLine+to-1, numbered(bodyLines[from:to], firstLine+from))
	if d := firstDifference(anchor, strings.TrimSpace(bodyLines[best])); d >= 0 {
		a, b := anchor[d:], strings.TrimSpace(bodyLines[best])[d:]
		msg += fmt.Sprintf("\n    line %d differs from yours from column %d: yours has %q, the atom has %q", firstLine+best, d+1, clip(a, 30), clip(b, 30))
	}
	return msg
}

func clip(s string, n int) string {
	if len(s) > n {
		return s[:n] + "..."
	}
	return s
}

func numbered(lines []string, first int) string {
	var sb strings.Builder
	for i, l := range lines {
		sb.WriteString(fmt.Sprintf("    %5d| %s\n", first+i, strings.TrimRight(l, "\r")))
	}
	return strings.TrimRight(sb.String(), "\n")
}

func firstDifference(a, b string) int {
	n := min(len(a), len(b))
	for i := 0; i < n; i++ {
		if a[i] != b[i] {
			return i
		}
	}
	if len(a) != len(b) {
		return n
	}
	return -1
}

// similarity is 1 for equal strings and falls to 0 as they diverge: one
// minus the edit distance over the longer length.
func similarity(a, b string) float64 {
	if a == "" || b == "" {
		return 0
	}
	if len(a) > 400 {
		a = a[:400]
	}
	if len(b) > 400 {
		b = b[:400]
	}
	prev := make([]int, len(b)+1)
	cur := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev, cur = cur, prev
	}
	return 1 - float64(prev[len(b)])/float64(max(len(a), len(b)))
}

// FormatChanges renders what an edit changed, as removed and added lines.
func FormatChanges(changes []Change) string {
	var sb strings.Builder
	for _, c := range changes {
		where := fmt.Sprintf("line %d", c.Line)
		if c.Section != "" {
			where += " (" + c.Section + ")"
		}
		sb.WriteString("@@ " + where + "\n")
		for _, l := range c.OldLines {
			sb.WriteString("- " + l + "\n")
		}
		for _, l := range c.NewLines {
			sb.WriteString("+ " + l + "\n")
		}
	}
	return sb.String()
}

// EditFile applies edits to the atom at path and writes the result. It
// keeps the guard on STABLE BUSINESS atoms (force overrides it) and
// reports the atom's id, like every other write.
func EditFile(path string, edits []Edit, force bool) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("%s does not exist: passages can only be replaced in an existing atom", path)
		}
		return "", fmt.Errorf("error reading file: %v", err)
	}
	content := string(raw)
	start := bodyStart(content)
	if start < 0 {
		return "", fmt.Errorf("could not find valid YAML frontmatter in %s", path)
	}
	fmLines := strings.Split(strings.ReplaceAll(content[:start], "\r\n", "\n"), "\n")
	id := frontmatterValue(fmLines, "id")
	if id == "" {
		id = strings.TrimSuffix(filepath.Base(path), ".atom.md")
	}
	if !force && strings.EqualFold(frontmatterValue(fmLines, "status"), "STABLE") && strings.EqualFold(frontmatterValue(fmLines, "layer"), "BUSINESS") {
		return "", fmt.Errorf("refusing to modify STABLE BUSINESS atom '%s' without confirmation: this atom requires human sign-off (ATD.md governance). Re-run with --force (CLI) or force:true (MCP) to override.", id)
	}
	result, changes, err := ApplyEdits(content, edits)
	if err != nil {
		return "", fmt.Errorf("atom id=%s (%s) not changed:\n%v", id, filepath.Base(path), err)
	}
	info, statErr := os.Stat(path)
	mode := os.FileMode(0644)
	if statErr == nil {
		mode = info.Mode()
	}
	if err := os.WriteFile(path, []byte(result), mode); err != nil {
		return "", fmt.Errorf("error writing file %s: %v", path, err)
	}
	noun := "passages"
	if len(changes) == 1 {
		noun = "passage"
	}
	logMsg := fmt.Sprintf("Updated atom id=%s (%s) | %d %s replaced", id, filepath.Base(path), len(changes), noun)
	config.Log("atd-update", logMsg)
	out := "Success: " + logMsg + "\n" + strings.TrimRight(FormatChanges(changes), "\n")
	if otherHeadings(result[start:]) > otherHeadings(content[start:]) {
		out += "\n" + otherHeadingNote
	}
	return out, nil
}
