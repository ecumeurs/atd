package guards

import (
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const sizeList = "internal/guards/size-list.txt"

const (
	maxFunction = 200
	maxNesting  = 5
	maxFile     = 600
)

var limits = map[string]int{"func": maxFunction, "nesting": maxNesting, "file": maxFile}

// measured is one figure that a limit applies to.
type measured struct {
	key    string // the list line without its figure
	at     string // file and line, for the message
	what   string
	figure int
}

func (m measured) says(kind string) string {
	switch kind {
	case "func":
		return fmt.Sprintf("%s: %s is %d lines", m.at, m.what, m.figure)
	case "nesting":
		return fmt.Sprintf("%s: %s nests %d blocks", m.at, m.what, m.figure)
	}
	return fmt.Sprintf("%s: the file is %d lines", m.at, m.figure)
}

func measure(root string) ([]measured, error) {
	files, err := sources(root)
	if err != nil {
		return nil, err
	}
	var out []measured
	for _, s := range files {
		out = append(out, measured{key: "file " + s.path, at: s.path, figure: s.lines})
		for _, f := range s.functions() {
			at := fmt.Sprintf("%s:%d", s.path, f.line)
			out = append(out,
				measured{key: "func " + s.path + " " + f.name, at: at, what: f.name, figure: f.length},
				measured{key: "nesting " + s.path + " " + f.name, at: at, what: f.name, figure: f.nesting})
		}
	}
	return out, nil
}

// readSizeList maps each listed item to its recorded figure.
func readSizeList(path string) (map[string]int, error) {
	lines, err := listLines(path)
	if err != nil {
		return nil, err
	}
	out := map[string]int{}
	for _, fields := range lines {
		line := strings.Join(fields, " ")
		want := map[string]int{"func": 4, "nesting": 4, "file": 3}[fields[0]]
		if len(fields) != want {
			return nil, fmt.Errorf("%s: bad line %q", filepath.Base(path), line)
		}
		key := strings.Join(fields[:want-1], " ")
		figure, err := strconv.Atoi(fields[want-1])
		if _, twice := out[key]; twice || err != nil {
			return nil, fmt.Errorf("%s: bad or repeated line %q", filepath.Base(path), line)
		}
		out[key] = figure
	}
	return out, nil
}

// checkSize returns what fails the limits, and notes on listed figures that can
// be lowered.
func checkSize(root, listPath string) (problems, notes []string, err error) {
	listed, err := readSizeList(listPath)
	if err != nil {
		return nil, nil, err
	}
	all, err := measure(root)
	if err != nil {
		return nil, nil, err
	}
	list := filepath.Base(listPath)
	for _, m := range all {
		kind, _, _ := strings.Cut(m.key, " ")
		limit := limits[kind]
		recorded, known := listed[m.key]
		delete(listed, m.key)
		switch {
		case !known && m.figure > limit:
			problems = append(problems, fmt.Sprintf("%s, over the limit of %d", m.says(kind), limit))
		case known && m.figure <= limit:
			problems = append(problems, fmt.Sprintf("%s, within the limit of %d; remove the line %q from %s",
				m.says(kind), limit, fmt.Sprintf("%s %d", m.key, recorded), list))
		case known && m.figure > recorded:
			problems = append(problems, fmt.Sprintf("%s, listed at %d and grown (limit of %d)", m.says(kind), recorded, limit))
		case known && m.figure < recorded:
			notes = append(notes, fmt.Sprintf("%s, listed at %d: lower the figure in %s", m.says(kind), recorded, list))
		}
	}
	for key, figure := range listed {
		problems = append(problems, fmt.Sprintf("%s: %q is gone; remove the line", list, fmt.Sprintf("%s %d", key, figure)))
	}
	slices.Sort(problems)
	return problems, notes, nil
}

func TestSizeLimits(t *testing.T) {
	problems, notes, err := checkSize("../..", "../../"+sizeList)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range notes {
		t.Log(n)
	}
	for _, p := range problems {
		t.Error(p)
	}
}

// body returns a function of exactly n lines.
func body(name string, n int) string {
	return "func " + name + "() {\n" + strings.Repeat("\t_ = 0\n", n-2) + "}\n"
}

// nested returns a function with n blocks inside one another.
func nested(name string, n int) string {
	return "func " + name + "() {\n" + strings.Repeat("if true {\n", n) + strings.Repeat("}\n", n) + "}\n"
}

// file returns a Go file of exactly n lines.
func file(n int) string {
	return "package p\n" + strings.Repeat("\n", n-1)
}

func TestSizeGuardPlanted(t *testing.T) {
	cases := []struct {
		name   string
		source string
		list   string
		want   []string // substrings of the one problem; none means no problem
	}{
		{name: "at the limits", source: "package p\n" + body("A", 200) + nested("B", 5)},
		{name: "file at the limit", source: file(600)},
		{name: "long function", source: "package p\n" + body("Long", 201),
			want: []string{"a/x.go", "Long", "201 lines", "limit of 200"}},
		{name: "long method", source: "package p\ntype T struct{}\n" + strings.Replace(body("M", 201), "func M", "func (t *T) M", 1),
			want: []string{"(*T).M", "201 lines"}},
		{name: "long function literal of a package variable",
			source: "package p\nvar cmd = &struct{ Run func() }{\n\tRun: " + strings.TrimSpace(strings.Replace(body("", 201), "func ", "func", 1)) + ",\n}\n",
			want:   []string{"cmd.Run", "201 lines", "limit of 200"}},
		{name: "deep nesting", source: "package p\n" + nested("Deep", 6),
			want: []string{"a/x.go", "Deep", "nests 6", "limit of 5"}},
		{name: "function literal counts as a level", source: "package p\nfunc F() {\n_ = func() {\n" + strings.Repeat("if true {\n", 5) + strings.Repeat("}\n", 5) + "}\n}\n",
			want: []string{"nests 6"}},
		{name: "else chain is one level", source: "package p\nfunc F() {\n" + strings.Repeat("if true {\n", 4) +
			"if true {\n} else if true {\n} else if true {\n} else {\n}\n" + strings.Repeat("}\n", 4) + "}\n"},
		{name: "switch is one level", source: "package p\nfunc F(x int) {\nswitch x {\ncase 1:\n" +
			strings.Repeat("if true {\n", 4) + strings.Repeat("}\n", 4) + "}\n}\n"},
		{name: "long file", source: file(601),
			want: []string{"a/x.go", "601 lines", "limit of 600"}},
		{name: "listed, unchanged", source: "package p\n" + body("Long", 201), list: "func a/x.go Long 201"},
		{name: "listed, shrunk but still over", source: "package p\n" + body("Long", 201), list: "func a/x.go Long 250"},
		{name: "listed function grew", source: "package p\n" + body("Long", 202), list: "func a/x.go Long 201",
			want: []string{"a/x.go", "Long", "202 lines", "listed at 201", "limit of 200"}},
		{name: "listed nesting grew", source: "package p\n" + nested("Deep", 7), list: "nesting a/x.go Deep 6",
			want: []string{"Deep", "nests 7", "listed at 6", "limit of 5"}},
		{name: "listed file grew", source: file(602), list: "file a/x.go 601",
			want: []string{"a/x.go", "602 lines", "listed at 601", "limit of 600"}},
		{name: "listed function is gone", source: "package p\n", list: "func a/x.go Long 201",
			want: []string{"func a/x.go Long", "gone", "remove the line"}},
		{name: "listed file is gone", source: "package p\n", list: "file a/gone.go 700",
			want: []string{"a/gone.go", "gone", "remove the line"}},
		{name: "listed item is within the limit", source: "package p\n" + body("Long", 200), list: "func a/x.go Long 201",
			want: []string{"Long", "200", "limit of 200", "remove the line"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := plant(t, map[string]string{
				"a/x.go": c.source,
				// Out of scope: tests and test data.
				"a/x_test.go":       file(700),
				"a/testdata/big.go": file(700),
				"list.txt":          "# comment\n\n" + c.list + "\n",
			})
			problems, _, err := checkSize(dir, dir+"/list.txt")
			if err != nil {
				t.Fatal(err)
			}
			wantOne(t, problems, c.want)
		})
	}
}

func TestSizeGuardRefusesABadList(t *testing.T) {
	for _, list := range []string{"func a/x.go Long", "func a/x.go Long many", "depth a/x.go F 9", "file a/x.go 700\nfile a/x.go 800"} {
		t.Run(fmt.Sprintf("%q", list), func(t *testing.T) {
			dir := plant(t, map[string]string{"list.txt": list + "\n"})
			if _, _, err := checkSize(dir, dir+"/list.txt"); err == nil {
				t.Error("accepted")
			}
		})
	}
}
