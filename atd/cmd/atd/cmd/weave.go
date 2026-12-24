package cmd

// @spec-link [[mechanic_atd_weave]]

import (
	"atd-tools/config"
	"atd-tools/pkg/exploration"
	"atd-tools/pkg/workspace"
	"fmt"

	"github.com/spf13/cobra"
)

var weaveCmd = &cobra.Command{
	Use:   "weave",
	Short: "Bi-directionally link ATD atoms based on parent declarations",
	Long: `Crawl all ATD atoms to discover parent relationships and
automatically update the 'dependents' field in each atom file.

It writes the atoms of the current project only, and leaves a dependent that
belongs to another project, [[project:atom_id]], as it is. The --workspace flag
only requires that there is a workspace.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		docsDir, _ := cmd.Flags().GetString("docs")
		wsFlag, _ := cmd.Flags().GetBool("workspace")

		if wsFlag {
			if _, err := workspace.LoadWorkspace(config.ProjectRoot()); err != nil {
				return fmt.Errorf("--workspace: %w", err)
			}
		}

		if docsDir == "" {
			docsDir = config.DocsDir()
		}

		explorer := exploration.NewExplorer(config.ProjectRoot(), docsDir)
		text, err := explorer.Weave()
		if err != nil {
			return err
		}
		fmt.Println(text)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(weaveCmd)
	weaveCmd.Flags().String("docs", "", "Override docs directory")
	weaveCmd.Flags().Bool("workspace", false, "Fail if there is no workspace")
}
