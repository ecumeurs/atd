package cmd
// @spec-link [[service_atd_search]]

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"atd-tools/config"
	"atd-tools/pkg/exploration"
	"atd-tools/pkg/indexer"
	"atd-tools/pkg/ollama"
	"github.com/spf13/cobra"
)

var searchCmd = &cobra.Command{
	Use:   "search",
	Short: "Search semantically or via keyword",
	Long: `Search the indexed codebase semantically using Nomic embeddings,
or perform a literal keyword search across files.

Semantic search requires a previously built index (via 'atd index').
Grep mode performs a direct search on the filesystem.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		query, _ := cmd.Flags().GetString("query")
		keyword, _ := cmd.Flags().GetString("grep")

		limit, _ := cmd.Flags().GetInt("limit")
		if limit < 0 {
			return fmt.Errorf("--limit is a number of results: %d is negative", limit)
		}

		// Without this the search would fall back to a literal one.
		if query != "" && keyword == "" {
			if _, err := ollama.ResolveProvider(config.EmbedTask); err != nil {
				return fmt.Errorf("semantic search needs an embedding model (e.g. nomic-embed-text): %w", err)
			}
		}

		dbPath, _ := cmd.Flags().GetString("db")
		scope, _ := cmd.Flags().GetString("scope")
		pathsOnly, _ := cmd.Flags().GetBool("paths-only")

		if query == "" && keyword == "" {
			return fmt.Errorf("either --query (semantic) or --grep (keyword) must be specified")
		}

		if keyword != "" {
			out, err := runGrepSearch(keyword, pathsOnly)
			if err != nil {
				return err
			}
			fmt.Println(out)
			return nil
		}

		if dbPath == "" {
			dbPath = config.IndexDBPath(config.DocsDir())
		}

		out, err := runSemanticSearch(query, dbPath, limit, scope, pathsOnly)
		if err != nil {
			return err
		}
		fmt.Println(out)
		return nil
	},
}

func runSemanticSearch(query, dbPath string, limit int, scope string, pathsOnly bool) (string, error) {
	var output strings.Builder
	opts := indexer.SearchOptions{
		Query:  query,
		DBPath: dbPath,
		Limit:  limit,
		Scope:  scope,
		Root:   config.ProjectRoot(),
	}
	answer, err := indexer.Search(opts)
	if err != nil {
		return "", err
	}
	printNotices(answer.Notices)
	results := answer.Results

	if pathsOnly {
		return pathList(results), nil
	}
	if answer.Literal {
		return grepReport(query, results), nil
	}

	output.WriteString(fmt.Sprintf("--- Top %d Semantic Matches ---\n\n", limit))
	if len(results) == 0 {
		output.WriteString("(0 results)\n")
		return output.String(), nil
	}
	for i, res := range results {
		output.WriteString(fmt.Sprintf("[Match %d] File: %s (Similarity: %.4f)\n%s\n\n", i+1, res.FilePath, res.Similarity, res.ChunkText))
	}
	return output.String(), nil
}

// printNotices tells the user, away from the answer, what a search did instead
// of what was asked.
func printNotices(notices []string) {
	for _, n := range notices {
		fmt.Fprintln(os.Stderr, n)
	}
}

func runGrepSearch(keyword string, pathsOnly bool) (string, error) {
	results, err := exploration.GrepSearch(keyword, config.ProjectRoot(), "")
	if err != nil {
		return "", err
	}
	if pathsOnly {
		return pathList(results), nil
	}
	return grepReport(keyword, results), nil
}

// pathList names each file of the results once, by its absolute path.
func pathList(results []exploration.SearchResult) string {
	var output strings.Builder
	uniquePaths := make(map[string]bool)
	for _, res := range results {
		abs := res.FilePath
		if !filepath.IsAbs(abs) {
			abs = filepath.Join(config.ProjectRoot(), abs)
		}
		uniquePaths[abs] = true
	}
	for path := range uniquePaths {
		output.WriteString(path)
		output.WriteString("\n")
	}
	return output.String()
}

// grepReport is the answer of a literal search.
func grepReport(keyword string, results []exploration.SearchResult) string {
	var output strings.Builder
	for _, res := range results {
		output.WriteString(fmt.Sprintf("Grep: Found match in %s\n", res.FilePath))
	}
	output.WriteString(fmt.Sprintf("Sweeping complete. Found %d matches for '%s'.\n", len(results), keyword))
	return output.String()
}

func init() {
	quiet(searchCmd)
	rootCmd.AddCommand(searchCmd)
	searchCmd.Flags().StringP("query", "q", "", "Semantic search query")
	searchCmd.Flags().String("db", "", "Path to SQLite database")
	searchCmd.Flags().IntP("limit", "l", 5, "Number of results to return")
	searchCmd.Flags().StringP("grep", "g", "", "Literal keyword search (grep mode)")
	searchCmd.Flags().String("scope", "all", "Search scope: code|docs|all")
	searchCmd.Flags().BoolP("paths-only", "P", false, "Return only a list of file paths")
}
