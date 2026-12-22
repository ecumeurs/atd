package cmd

import (
	"fmt"
	"os"

	"atd-tools/pkg/coverage"

	"github.com/spf13/cobra"
)

// @spec-link [[service_atd_check]]
var coverageCheckCmd = &cobra.Command{
	Use:   "check [--since <base>]",
	Short: "Check the atoms a change touched: implementation links, test links, link problems",
	Long: `check reports, for a set of atoms, how many @spec-link and @test-link tags
point at each, and what is wrong with the tags the change added.

Which atoms:
  atd check                  everything changed since HEAD: staged, unstaged and
                             untracked files (nothing committed)
  atd check --since <base>   everything changed since <base>: commits, staged,
                             unstaged and untracked files, tests included.
                             <base> is a commit, branch or tag: HEAD~3, main,
                             the sha where the work started. THIS is the command
                             for "check the work that was done".
  atd check --staged         only what the next commit would record
  atd check --atom <id>      one atom
  atd check --file <path>    the atoms linked from one source or test file
                             (relative, ./ or absolute path: same answer)
  atd check --full           every atom of the project
  atd check <git-diff-args>  older form, e.g. "atd check main...HEAD": the
                             files git diff reports for those arguments

In a change scope an atom is in when its .atom.md file changed, or when the
change touched a declaration that carries a tag for it. A tag attached to no
declaration (file-wide) brings its atom in whenever its file changes.
--whole-files brings in every atom linked from a changed file instead.
An atom is also in when the change removed a link to it (a tag, a tagged
declaration or a whole file was deleted): the report lists those links, and
an atom left without implementation or tests fails --strict.

The first lines of the report say what was looked at: the base, the number of
files, how many were committed, staged, unstaged and untracked.

Status column: OK, NO_IMPL (no @spec-link), NO_TESTS (no @test-link),
DEPRECATED, and N/A for REQUIREMENT, USER_STORY, VISION and CONTRACT atoms,
which code never links.

Exit status:
  0  atoms were checked; nothing below applies
  1  the command could not run (bad base, not a git repository, unknown atom)
  2  the change added a tag that names no atom, is attached to no declaration,
     or links a REQUIREMENT / USER_STORY / VISION / CONTRACT atom outside an
     end-to-end test; or, with --strict, an atom in scope is NO_IMPL or NO_TESTS
  3  nothing was in scope, so nothing was checked. This is not a pass.

Pass --semantic to also run LLM compliance checks per @spec-link (slow, needs
a model; everything else here works offline).`,
	RunE: func(cmd *cobra.Command, args []string) error {
		o := coverage.Options{GitArgs: args}
		o.AtomID, _ = cmd.Flags().GetString("atom")
		o.File, _ = cmd.Flags().GetString("file")
		o.DocsDir, _ = cmd.Flags().GetString("docs")
		o.Full, _ = cmd.Flags().GetBool("full")
		o.Semantic, _ = cmd.Flags().GetBool("semantic")
		o.Since, _ = cmd.Flags().GetString("since")
		o.Staged, _ = cmd.Flags().GetBool("staged")
		o.Strict, _ = cmd.Flags().GetBool("strict")
		o.WholeFiles, _ = cmd.Flags().GetBool("whole-files")
		o.Untagged, _ = cmd.Flags().GetBool("untagged")
		outPath, _ := cmd.Flags().GetString("out")

		modes := 0
		for _, on := range []bool{o.AtomID != "", o.File != "", o.Full, o.Since != "", o.Staged, len(args) > 0} {
			if on {
				modes++
			}
		}
		if modes > 1 {
			return fmt.Errorf("choose one scope: --since, --staged, --atom, --file, --full, or git diff arguments")
		}

		res, err := coverage.Run(o)
		if err != nil {
			return err
		}

		if outPath != "" {
			if err := os.WriteFile(outPath, []byte(res.Text), 0644); err != nil {
				return fmt.Errorf("failed to write report to %s: %v", outPath, err)
			}
			fmt.Printf("Coverage report written to %s\n", outPath)
		} else {
			fmt.Print(res.Text)
		}
		if res.Exit != 0 {
			return &ExitError{Code: res.Exit}
		}
		return nil
	},
}

// runCoverageCheck is the shared entry point for the MCP handlers (atd_check,
// atd_test_links); it returns the same report text the CLI prints.
func runCoverageCheck(mode, atomID, filePath, docsDir string, full, semantic bool, gitArgs []string) (string, error) {
	report, err := coverage.GenerateReport(mode, atomID, filePath, docsDir, full, semantic, gitArgs)
	if err != nil {
		return "", err
	}
	return report.Text, nil
}

func init() {
	quiet(coverageCheckCmd)
	rootCmd.AddCommand(coverageCheckCmd)
	coverageCheckCmd.Flags().String("since", "", "Check everything changed since this commit, branch or tag (committed, staged, unstaged, untracked)")
	coverageCheckCmd.Flags().Bool("staged", false, "Check only what is staged for the next commit")
	coverageCheckCmd.Flags().String("atom", "", "Check full coverage for one atom ID")
	coverageCheckCmd.Flags().String("file", "", "Check the atoms linked from one source or test file")
	coverageCheckCmd.Flags().Bool("full", false, "Check entire project coverage")
	coverageCheckCmd.Flags().Bool("strict", false, "Exit 2 when an atom in scope has no implementation or no tests")
	coverageCheckCmd.Flags().Bool("whole-files", false, "In a change scope, include every atom linked from a changed file")
	coverageCheckCmd.Flags().Bool("untagged", false, "In a change scope, list the changed declarations no tag covers")
	coverageCheckCmd.Flags().Bool("semantic", false, "Run LLM compliance check per @spec-link (slow)")
	coverageCheckCmd.Flags().String("out", "", "Write report to file")
	coverageCheckCmd.Flags().String("docs", "", "Override docs directory")
}
