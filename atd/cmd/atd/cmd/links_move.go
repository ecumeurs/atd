package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"atd-tools/config"
	"atd-tools/pkg/atom"
	"atd-tools/pkg/exploration"
	"atd-tools/pkg/links"

	"github.com/spf13/cobra"
)

var linksMoveCmd = &cobra.Command{
	Use:   "move [file|dir ...]",
	Short: "Move file-wide tags onto the declarations they are about",
	Long: `move deals with the tags that sit at the top of a file, attached to nothing.

Without flags it changes nothing: it lists every file-wide tag with the
declaration(s) it would move to, or "?" when atd is not sure.

atd proposes a target in one case only, which does not rest on judgment: the
file declares a single thing (for a @test-link, a single test). Every other
tag is left alone: which of a file's declarations an atom is about is a
judgment, no model is involved here, and a guess is never written. A
file-wide tag is honest; a wrong declaration is not.

  atd links move [paths]            list the proposals
  atd links move --write [paths]    apply the proposals that have a target;
                                    review the result with git diff
  atd links move <file> --atom <id> --to <declaration> [--to <declaration> ...]
                                    you decide: move that atom's file-wide tag
                                    in <file> onto the named declarations (names
                                    or line numbers, as "atd links <file>" shows)

Each move is read back before it is written: the tag must attach to every
target and no longer be file-wide, or the file is left untouched.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		write, _ := cmd.Flags().GetBool("write")
		asJSON, _ := cmd.Flags().GetBool("json")
		atomID, _ := cmd.Flags().GetString("atom")
		to, _ := cmd.Flags().GetStringArray("to")

		explorer := exploration.NewExplorer(config.ProjectRoot(), config.DocsDir())
		if err := explorer.Load(false); err != nil {
			return fmt.Errorf("failed to load ATD graph: %v", err)
		}
		paths, err := projectPaths(explorer.ProjectRoot, args)
		if err != nil {
			return err
		}
		if len(to) > 0 || atomID != "" {
			if len(to) == 0 || atomID == "" || len(paths) != 1 {
				return fmt.Errorf("an explicit move needs one file, --atom <id> and at least one --to <declaration>")
			}
			return explicitMove(explorer, paths[0], strings.Trim(atomID, "[]"), to)
		}

		props := proposeMoves(explorer, paths)
		if asJSON {
			return printJSON(props)
		}
		moved, unsure, failed := 0, 0, 0
		last := ""
		for _, p := range props {
			if p.Tag.File != last {
				fmt.Println(p.Tag.File)
				last = p.Tag.File
			}
			target := "?"
			note := p.Reason
			if len(p.Targets) > 0 {
				target = strings.Join(p.Targets, ", ")
				note = p.Rule
			}
			fmt.Printf("  %d @%s-link [[%s]] -> %s  (%s)\n", p.Tag.Line, p.Tag.Kind, p.Tag.ID, target, note)
			if len(p.Targets) == 0 {
				unsure++
			} else {
				moved++
			}
		}
		if write {
			moved, failed = applyMoves(explorer, props)
		}
		verb := "can be moved without judgment (--write does it)"
		if write {
			verb = "moved"
		}
		fmt.Printf("\n%d file-wide tags: %d %s, %d left for a decision", len(props), moved, verb, unsure)
		if failed > 0 {
			fmt.Printf(", %d could not be written", failed)
		}
		fmt.Println(".")
		if unsure > 0 {
			fmt.Println("To decide one: atd links move <file> --atom <id> --to <declaration> [--to <declaration> ...]")
		}
		return nil
	},
}


// proposeMoves lists a proposal for every file-wide tag under paths that
// names a known atom, by file and line.
//
// @spec-link [[service_atd_links_move]]
func proposeMoves(e *exploration.Explorer, paths []string) []links.Proposal {
	var props []links.Proposal
	add := func(t links.Tag, atomID string, e2e bool) {
		if t.Scope != links.ScopeFile || !underAny(t.File, paths) {
			return
		}
		// A tag that should not be in this file at all is not moved to a
		// better place in it.
		if node, err := e.ResolveAtom(atomID); err == nil && !atom.IsCodeLinkable(node.Type) && !e2e {
			props = append(props, links.Proposal{Tag: t, Reason: node.Type + " atoms are not linked from code or unit tests: remove this tag"})
			return
		}
		props = append(props, links.Propose(e.Scans[t.File], t))
	}
	for _, sl := range e.SpecLinks {
		add(sl.Tag, sl.AtomID, sl.E2E)
	}
	for _, tl := range e.TestLinks {
		add(tl.Tag, tl.AtomID, tl.E2E)
	}
	sort.SliceStable(props, func(i, j int) bool {
		if props[i].Tag.File != props[j].Tag.File {
			return props[i].Tag.File < props[j].Tag.File
		}
		return props[i].Tag.Line < props[j].Tag.Line
	})
	return props
}

// applyMoves writes the proposals that have targets, file by file. Within
// a file the moves are applied one at a time on fresh scans, because each
// one shifts the lines of the others.
func applyMoves(e *exploration.Explorer, props []links.Proposal) (moved, failed int) {
	opts := links.Options{E2EPatterns: e.Config.E2EPaths}
	byFile := map[string][]links.Proposal{}
	var files []string
	for _, p := range props {
		if len(p.Targets) == 0 {
			continue
		}
		if _, ok := byFile[p.Tag.File]; !ok {
			files = append(files, p.Tag.File)
		}
		byFile[p.Tag.File] = append(byFile[p.Tag.File], p)
	}
	for _, f := range files {
		abs := filepath.Join(e.ProjectRoot, f)
		content, err := os.ReadFile(abs)
		if err != nil {
			failed += len(byFile[f])
			continue
		}
		changed := false
		for _, p := range byFile[f] {
			// Find the tag again: earlier moves in this file shifted it.
			var cur *links.Tag
			for _, t := range links.ScanFile(f, content, opts).Tags {
				if t.Scope == links.ScopeFile && t.Kind == p.Tag.Kind && t.ID == p.Tag.ID {
					t := t
					cur = &t
					break
				}
			}
			if cur == nil {
				failed++
				continue
			}
			out, err := links.Move(f, content, *cur, p.Targets, opts)
			if err != nil {
				fmt.Fprintf(os.Stderr, "  not moved: %v\n", err)
				failed++
				continue
			}
			content, changed = out, true
			moved++
		}
		if changed {
			if err := os.WriteFile(abs, content, fileMode(abs)); err != nil {
				fmt.Fprintf(os.Stderr, "  cannot write %s: %v\n", f, err)
			}
		}
	}
	return moved, failed
}

func fileMode(path string) os.FileMode {
	if info, err := os.Stat(path); err == nil {
		return info.Mode()
	}
	return 0644
}

func explicitMove(e *exploration.Explorer, file, atomID string, to []string) error {
	fs := e.Scans[file]
	if fs == nil {
		return fmt.Errorf("%s carries no tag", file)
	}
	canonical, err := e.CanonicalAtomID(atomID)
	if err != nil {
		return fmt.Errorf("atom '%s' does not exist", atomID)
	}
	opts := links.Options{E2EPatterns: e.Config.E2EPaths}
	abs := filepath.Join(e.ProjectRoot, file)
	content, err := os.ReadFile(abs)
	if err != nil {
		return err
	}
	n := 0
	for {
		var cur *links.Tag
		for _, t := range links.ScanFile(file, content, opts).Tags {
			if id, ok := e.ResolveTagID(t.ID); ok && id == canonical && t.Scope == links.ScopeFile {
				t := t
				cur = &t
				break
			}
		}
		if cur == nil {
			break
		}
		out, err := links.Move(file, content, *cur, to, opts)
		if err != nil {
			return err
		}
		content = out
		n++
	}
	if n == 0 {
		return fmt.Errorf("%s has no file-wide tag for [[%s]] (atd links %s shows what it has)", file, atomID, file)
	}
	if err := os.WriteFile(abs, content, fileMode(abs)); err != nil {
		return err
	}
	fmt.Printf("Moved [[%s]] in %s onto: %s\n", atomID, file, strings.Join(to, ", "))
	return nil
}

func init() {
	quiet(linksMoveCmd)
	linksCmd.AddCommand(linksMoveCmd)
	linksMoveCmd.Flags().Bool("write", false, "Apply the proposals that have a target")
	linksMoveCmd.Flags().Bool("json", false, "Print the proposals as JSON")
	linksMoveCmd.Flags().String("atom", "", "Explicit move: the atom whose file-wide tag to move")
	linksMoveCmd.Flags().StringArray("to", nil, "Explicit move: a declaration (name or line) to put the tag on; repeatable")
}
