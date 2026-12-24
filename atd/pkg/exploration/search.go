package exploration

import (
	"os"
	"path/filepath"
	"strings"

	"atd-tools/config"
	"atd-tools/pkg/atom"
)

type SearchResult struct {
	FilePath   string  `json:"file_path"`
	ChunkText  string  `json:"chunk_text"`
	Similarity float64 `json:"similarity"`
	Project    string  `json:"project"` // Which project this belongs to
	// Stale is true when the indexed chunk no longer reflects the live file:
	// the backing file at FilePath is missing, or its current mtime differs
	// from the mtime recorded when the chunk was indexed. Callers should
	// treat a Stale result as historical ("here's what used to be here")
	// rather than as current code/doc content.
	Stale bool `json:"stale"`
}

func GrepSearch(keyword, root, projectName string) ([]SearchResult, error) {
	snap := config.Snapshot()
	return GrepSearchWithConfig(keyword, root, projectName, &snap)
}

func GrepSearchWithConfig(keyword, root, projectName string, cfg *config.Config) ([]SearchResult, error) {
	var results []SearchResult
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil { return nil }
		if info.IsDir() || strings.Contains(path, "/.git/") || strings.Contains(path, "/.atd") {
			return nil
		}

		ext := filepath.Ext(path)
		if !cfg.SupportedExtensions[ext] && !strings.HasSuffix(path, ".atom.md") {
			return nil
		}

		content, err := os.ReadFile(path)
		if err != nil { return nil }

		if strings.Contains(string(content), keyword) {
			if strings.HasSuffix(path, ".atom.md") && atom.FileIsDeprecated(path) {
				return nil
			}
			rel, _ := filepath.Rel(root, path)
			results = append(results, SearchResult{
				FilePath:  rel,
				ChunkText: "Keyword match found.", // Grep mode doesn't provide chunks easily here
				Project:   projectName,
			})
		}
		return nil
	})
	return results, err
}
