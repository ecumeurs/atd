// Package guards holds the tests that keep the size limits and the direction of
// dependencies; this file is what they measure with.
package guards

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// source is one Go file of the module, tests excluded.
type source struct {
	path  string // from the module root, with slashes
	lines int
	ast   *ast.File
	fset  *token.FileSet
}

// function is a declared function, or a function literal outside any.
type function struct {
	name    string
	line    int
	length  int
	nesting int
}

func sources(root string) ([]source, error) {
	var out []source
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		ignored := path != root && (strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_"))
		if d.IsDir() {
			if ignored || (path != root && (name == "testdata" || name == "vendor")) {
				return fs.SkipDir
			}
			return nil
		}
		if ignored || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			return nil
		}
		s, err := read(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		s.path = filepath.ToSlash(rel)
		out = append(out, s)
		return nil
	})
	return out, err
}

func read(path string) (source, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return source{}, err
	}
	s := source{fset: token.NewFileSet(), lines: bytes.Count(content, []byte("\n"))}
	if len(content) > 0 && content[len(content)-1] != '\n' {
		s.lines++
	}
	s.ast, err = parser.ParseFile(s.fset, path, content, parser.SkipObjectResolution)
	return s, err
}

// functions lists what the function limits apply to. A literal in a package
// variable, as a command's Run, is named after the variable and its field; a
// literal inside a function is part of that function. Names that repeat in a
// file, as init does, get #2, #3.
func (s source) functions() []function {
	var out []function
	seen := map[string]int{}
	add := func(name string, node ast.Node, body *ast.BlockStmt) {
		if seen[name]++; seen[name] > 1 {
			name += "#" + strconv.Itoa(seen[name])
		}
		first, last := s.fset.Position(node.Pos()).Line, s.fset.Position(node.End()).Line
		out = append(out, function{name: name, line: first, length: last - first + 1, nesting: nesting(body)})
	}
	for _, decl := range s.ast.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Body != nil {
				add(declName(d), d, d.Body)
			}
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				if v, ok := spec.(*ast.ValueSpec); ok {
					for i, value := range v.Values {
						literals(value, v.Names[min(i, len(v.Names)-1)].Name, add)
					}
				}
			}
		}
	}
	return out
}

func literals(node ast.Node, name string, add func(string, ast.Node, *ast.BlockStmt)) {
	ast.Inspect(node, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			add(name, n, n.Body)
			return false
		case *ast.KeyValueExpr:
			if key, ok := n.Key.(*ast.Ident); ok {
				literals(n.Value, name+"."+key.Name, add)
				return false
			}
		}
		return true
	})
}

func declName(d *ast.FuncDecl) string {
	if d.Recv == nil {
		return d.Name.Name
	}
	receiver, pointer := d.Recv.List[0].Type, false
	if star, ok := receiver.(*ast.StarExpr); ok {
		receiver, pointer = star.X, true
	}
	switch generic := receiver.(type) {
	case *ast.IndexExpr:
		receiver = generic.X
	case *ast.IndexListExpr:
		receiver = generic.X
	}
	name := fmt.Sprint(receiver)
	if pointer {
		name = "(*" + name + ")"
	}
	return name + "." + d.Name.Name
}

// nesting is how many blocks lie inside one another in a function, its own body
// not counted: an if, for, switch, select, function literal or bare block is one
// level, its case clauses none, and an else or else-if chain stays on the level
// of its first if.
func nesting(body *ast.BlockStmt) int {
	deepest, depth := 0, -1
	var open []bool // for each node entered, whether it is a block
	ast.Inspect(body, func(n ast.Node) bool {
		if n == nil {
			if open[len(open)-1] {
				depth--
			}
			open = open[:len(open)-1]
			return true
		}
		_, block := n.(*ast.BlockStmt)
		if block {
			depth++
			deepest = max(deepest, depth)
		}
		open = append(open, block)
		return true
	})
	return deepest
}

// listLines returns the fields of each line of a list, comments and blank lines
// left out.
func listLines(path string) ([][]string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var out [][]string
	for _, line := range strings.Split(string(content), "\n") {
		if fields := strings.Fields(line); len(fields) > 0 && !strings.HasPrefix(fields[0], "#") {
			out = append(out, fields)
		}
	}
	return out, nil
}
