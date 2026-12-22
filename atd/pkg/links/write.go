package links

import (
	"fmt"
	"strconv"
	"strings"
)

// FindDecl resolves a target given by a person to one declaration of a
// scanned file. target is a line number, a declaration name, or "" (valid
// only when the file has a single named declaration). On failure the error
// lists the declarations to choose from.
func FindDecl(fs *FileScan, target string) (int, error) {
	var named []int
	for i, d := range fs.Decls {
		if d.Named && !d.Skip && d.Kind != "sfc-block" {
			named = append(named, i)
		}
	}
	if n, err := strconv.Atoi(target); err == nil {
		if i := startingAt(fs, n); i >= 0 && !fs.Decls[i].Skip {
			return i, nil
		}
		if i := innermost(fs, n); i >= 0 {
			return i, nil
		}
		return -1, fmt.Errorf("line %d of %s is not in a declaration.\n%s", n, fs.File, declList(fs))
	}
	if target == "" {
		if len(named) == 1 {
			return named[0], nil
		}
		if len(named) == 0 {
			return -1, fmt.Errorf("%s has no declaration to carry the tag; give a line: %s:<line>", fs.File, fs.File)
		}
		return -1, fmt.Errorf("%s has %d declarations; say which one the atom is about (%s:<name> or %s:<line>).\n%s", fs.File, len(named), fs.File, fs.File, declList(fs))
	}
	var exact, loose []int
	// "Class.method" and "Class::method" name the same member.
	alt := strings.ReplaceAll(target, ".", "::")
	if strings.Contains(target, "::") {
		alt = strings.ReplaceAll(target, "::", ".")
	}
	for i, d := range fs.Decls {
		if d.Skip {
			continue
		}
		if d.Name == target || (d.Name == alt && !strings.Contains(target, " ")) {
			exact = append(exact, i)
		} else if declShortName(d.Name) == target {
			loose = append(loose, i)
		}
	}
	if len(exact) == 0 {
		exact = loose
	}
	if len(exact) > 1 {
		// "Grid" names the class and its constructor Grid::Grid: the
		// bare name of a type means the type.
		var types []int
		for _, i := range exact {
			if k := fs.Decls[i].Kind; k == "class" || k == "type" {
				types = append(types, i)
			}
		}
		if len(types) == 1 {
			exact = types
		}
	}
	switch len(exact) {
	case 1:
		return exact[0], nil
	case 0:
		return -1, fmt.Errorf("no declaration named %q in %s.\n%s", target, fs.File, declList(fs))
	}
	var where []string
	for _, i := range exact {
		where = append(where, fmt.Sprintf("%s:%d (%s)", fs.File, fs.Decls[i].Start, fs.Decls[i].Name))
	}
	return -1, fmt.Errorf("%q names %d declarations in %s; use a line instead: %s", target, len(exact), fs.File, strings.Join(where, ", "))
}

// declShortName strips what people leave out when naming a declaration:
// the keyword ("type T" -> "T") and the receiver or class ("(*T).M" -> "M").
func declShortName(name string) string {
	if k := strings.Index(name, "operator"); k >= 0 && (k == 0 || name[k-1] == ':') {
		return name[k:] // "Grid::operator[]" -> "operator[]"
	}
	if i := strings.LastIndexByte(name, ' '); i >= 0 && !strings.Contains(name, ": ") {
		name = name[i+1:]
	}
	if i := strings.LastIndex(name, "::"); i >= 0 {
		name = name[i+2:]
	}
	if i := strings.LastIndexByte(name, '.'); i >= 0 {
		name = name[i+1:]
	}
	return strings.TrimSuffix(name, "()")
}

func declList(fs *FileScan) string {
	var sb strings.Builder
	sb.WriteString("Declarations in " + fs.File + ":\n")
	n := 0
	for _, d := range fs.Decls {
		if d.Skip || !d.Named || d.Kind == "sfc-block" {
			continue
		}
		if n == 40 {
			sb.WriteString("  ...\n")
			break
		}
		n++
		sb.WriteString(fmt.Sprintf("  %s:%-5d %s\n", fs.File, d.Start, d.Name))
	}
	if n == 0 {
		sb.WriteString("  (none)\n")
	}
	return strings.TrimRight(sb.String(), "\n")
}

// commentFor returns the comment opening and closing to use on a line of
// the file (in a Vue component it depends on the block the line is in).
func commentFor(fs *FileScan, content []byte, line int) (string, string) {
	lg := languageFor(fs.File, content)
	if lg.family == famVue {
		for _, d := range fs.Decls {
			if d.Kind == "sfc-block" && d.Start < line && line <= d.End {
				switch d.Name {
				case "<script>":
					return "//", ""
				case "<style>":
					return "/*", "*/"
				}
			}
		}
		return "<!--", "-->"
	}
	return lg.lead, lg.trail
}

// Insert returns content with a tag for id written directly above line
// (1-based), indented like that line, in the file's own comment syntax.
// kind is "spec" or "test".
func Insert(fs *FileScan, content []byte, line int, kind, id string) ([]byte, error) {
	lines := strings.Split(string(content), "\n")
	if line < 1 || line > len(lines) {
		return nil, fmt.Errorf("line %d is outside %s (%d lines)", line, fs.File, len(lines))
	}
	target := lines[line-1]
	if line == 1 && strings.HasPrefix(target, "#!") {
		return nil, fmt.Errorf("line 1 of %s is the interpreter line; a tag cannot go above it", fs.File)
	}
	indent := target[:len(target)-len(strings.TrimLeft(target, " \t"))]
	lead, trail := commentFor(fs, content, line)
	tag := fmt.Sprintf("%s%s @%s-link [[%s]]", indent, lead, kind, id)
	if trail != "" {
		tag += " " + trail
	}
	if strings.HasSuffix(target, "\r") {
		tag += "\r"
	}
	out := make([]string, 0, len(lines)+1)
	out = append(out, lines[:line-1]...)
	out = append(out, tag)
	out = append(out, lines[line-1:]...)
	return []byte(strings.Join(out, "\n")), nil
}

// Add writes a tag for id on the declaration (or, in a file without
// declarations, the line) that target names, and returns the new content
// and the tag as it reads back. Nothing is returned unless a fresh scan of
// the result attaches the new tag exactly where it was asked to go.
func Add(rel string, content []byte, target, kind, id string, opts Options) ([]byte, Tag, error) {
	fs := ScanFile(rel, content, opts)
	if fs.Unsure != "" {
		return nil, Tag{}, fmt.Errorf("cannot place a tag in %s: %s", rel, fs.Unsure)
	}
	line := 0
	wantDecl := ""
	if i, err := FindDecl(fs, target); err == nil {
		d := fs.Decls[i]
		line, wantDecl = d.Start, d.Name
		for _, t := range fs.Tags {
			if t.Kind == kind && t.ID == id && t.Decl == i {
				return content, t, nil
			}
		}
	} else {
		n, numErr := strconv.Atoi(target)
		hasNamed := false
		for _, d := range fs.Decls {
			hasNamed = hasNamed || (d.Named && !d.Skip && d.Kind != "sfc-block")
		}
		if numErr != nil || hasNamed {
			return nil, Tag{}, err
		}
		line = n // a file without declarations: the tag goes above the line
		for _, t := range fs.Tags {
			if t.Kind == kind && t.ID == id && t.Start == n {
				return content, t, nil
			}
		}
	}
	out, err := Insert(fs, content, line, kind, id)
	if err != nil {
		return nil, Tag{}, err
	}
	after := ScanFile(rel, out, opts)
	for _, t := range after.Tags {
		if t.Line != line || t.ID != id || t.Kind != kind {
			continue
		}
		if t.Scope == ScopeFile || t.Scope == ScopeUnknown || (wantDecl != "" && t.DeclName != wantDecl) {
			break
		}
		return out, t, nil
	}
	return nil, Tag{}, fmt.Errorf("could not place the tag above %s:%d so that it reads back as attached there; nothing written", rel, line)
}
