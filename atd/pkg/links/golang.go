package links

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
)

var langGoLex = &language{name: "go", family: famBrace, line: []string{"//"}, block: [][2]string{{"/*", "*/"}}, quotes: "\"'`"}

// scanGo reads a Go file with the standard parser. On a syntax error the
// tags are still collected (with a plain lexer) but the file is reported
// as unsure, so no tag is given a placement that was not actually read.
func scanGo(rel string, content []byte) ([]Decl, []rawTag, string) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, rel, content, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil || f == nil {
		msg := "Go syntax error"
		if err != nil {
			msg = "Go syntax error: " + firstLine(err.Error())
		}
		return nil, lex(string(content), langGoLex).tags(), msg
	}
	ln := func(p token.Pos) int { return fset.Position(p).Line }
	isTestFile := strings.HasSuffix(rel, "_test.go")

	decls := []Decl{{Kind: "package", Skip: true, Start: ln(f.Package), End: ln(f.Package)}}
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			name, kind := d.Name.Name, "func"
			if d.Recv != nil && len(d.Recv.List) > 0 {
				name, kind = recvName(d.Recv.List[0].Type)+"."+name, "method"
			} else if isTestFile && isGoTestName(name) {
				kind = "test"
			}
			decls = append(decls, Decl{Name: name, Kind: kind, Named: true, Start: ln(d.Pos()), End: ln(d.End())})
		case *ast.GenDecl:
			if d.Tok == token.IMPORT {
				decls = append(decls, Decl{Kind: "import", Skip: true, Start: ln(d.Pos()), End: ln(d.End())})
				continue
			}
			word := d.Tok.String() // const, var, type
			grouped := d.Lparen.IsValid()
			var all []string
			var specs []Decl
			for _, s := range d.Specs {
				var name string
				switch s := s.(type) {
				case *ast.TypeSpec:
					name = s.Name.Name
				case *ast.ValueSpec:
					var ns []string
					for _, n := range s.Names {
						ns = append(ns, n.Name)
					}
					name = strings.Join(ns, ", ")
				}
				all = append(all, name)
				sd := Decl{Name: word + " " + name, Kind: word, Named: true, Start: ln(s.Pos()), End: ln(s.End())}
				if !grouped {
					sd.Start, sd.End = ln(d.Pos()), ln(d.End())
				}
				specs = append(specs, sd)
			}
			if grouped {
				label := strings.Join(all, ", ")
				if len(all) > 3 {
					label = strings.Join(all[:3], ", ") + ", ..."
				}
				decls = append(decls, Decl{Name: word + " (" + label + ")", Kind: word + "-group", Named: true, Container: true, Start: ln(d.Pos()), End: ln(d.End())})
			}
			decls = append(decls, specs...)
		}
	}

	lines := strings.Split(string(content), "\n")
	var raws []rawTag
	for _, g := range f.Comments {
		end := ln(g.End())
		for _, c := range g.List {
			start := fset.Position(c.Slash)
			for off, part := range strings.Split(c.Text, "\n") {
				for _, m := range tagRegex.FindAllStringSubmatch(part, -1) {
					r := rawTag{kind: m[1], id: m[2], line: start.Line + off, blockStart: ln(g.Pos()), blockEnd: end}
					if off == 0 && start.Line-1 < len(lines) && start.Column-1 <= len(lines[start.Line-1]) {
						r.trailing = strings.TrimSpace(lines[start.Line-1][:start.Column-1]) != ""
					}
					raws = append(raws, r)
				}
			}
		}
	}
	return decls, raws, ""
}

func isGoTestName(n string) bool {
	for _, p := range []string{"Test", "Benchmark", "Fuzz", "Example"} {
		if strings.HasPrefix(n, p) {
			return true
		}
	}
	return false
}

// recvName renders a method receiver the way Go people write it:
// "(*Game)" for a pointer receiver, "Game" for a value one.
func recvName(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.StarExpr:
		return "(*" + recvName(t.X) + ")"
	case *ast.Ident:
		return t.Name
	case *ast.IndexExpr:
		return recvName(t.X)
	case *ast.IndexListExpr:
		return recvName(t.X)
	case *ast.ParenExpr:
		return recvName(t.X)
	}
	return "?"
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}
