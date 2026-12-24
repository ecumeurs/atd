package cmd
// @spec-link [[service_atd_index]]

import (
	"errors"
	"fmt"
	"strings"
	"atd-tools/config"
	"atd-tools/pkg/indexer"
	"github.com/spf13/cobra"
)

var indexCmd = &cobra.Command{
	Use:   "index",
	Short: "Build a semantic vector index",
	Long: `Build a semantic vector index of source code and/or ATD documents.

Uses nomic-embed-text to generate embeddings stored in SQLite.
Files unchanged since last indexing are automatically skipped.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		targetDir, _ := cmd.Flags().GetString("dir")
		dbPath, _ := cmd.Flags().GetString("db")
		mode, _ := cmd.Flags().GetString("mode")

		if targetDir == "" {
			targetDir = "."
		}
		if dbPath == "" {
			dbPath = config.IndexDBPath(config.DocsDir())
		}
		
		report, err := indexer.Index(targetDir, dbPath, mode)
		if err != nil {
			return err
		}
		fmt.Println(report.Text)
		return leftOut(report.Left)
	},
}

// leftOut is the failure of an index that left files as they were, naming them.
func leftOut(left []indexer.FileFailure) error {
	if len(left) == 0 {
		return nil
	}
	var message strings.Builder
	fmt.Fprintf(&message, "%d file(s) not indexed, what the index held of them is kept:", len(left))
	for _, f := range left {
		fmt.Fprintf(&message, "\n  %s: %v", f.Path, f.Err)
	}
	message.WriteString("\nrun 'atd index' again to finish")
	return errors.New(message.String())
}

func init() {
	quiet(indexCmd)
	rootCmd.AddCommand(indexCmd)
	indexCmd.Flags().StringP("dir", "d", ".", "Directory to crawl and index")
	indexCmd.Flags().String("db", "", "Path to SQLite database")
	indexCmd.Flags().String("mode", "code", "Index mode: code|docs|all")
}