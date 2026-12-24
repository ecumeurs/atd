package exploration

import (
	"os"
	"path/filepath"
	"strings"

	"atd-tools/config"
	"atd-tools/pkg/atom"
	"atd-tools/pkg/workspace"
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

// GrepSearch looks for a literal text in the files of the project at root, read
// with the active settings.
func GrepSearch(keyword, root, projectName string) ([]SearchResult, error) {
	snap := config.Snapshot()
	return GrepSearchWithConfig(keyword, root, projectName, &snap)
}

// GrepSearchWithConfig is GrepSearch with other settings.
// @spec-link [[mechanic_search_grep]]
func GrepSearchWithConfig(keyword, root, projectName string, cfg *config.Config) ([]SearchResult, error) {
	p, err := workspace.With(root, "", *cfg)
	if err != nil {
		return nil, err
	}
	files, err := p.Files()
	if err != nil {
		return nil, err
	}
	var results []SearchResult
	for _, rel := range files {
		isAtom := strings.HasSuffix(rel, workspace.AtomSuffix)
		if !isAtom && !cfg.SupportedExtensions[filepath.Ext(rel)] {
			continue
		}
		path := filepath.Join(root, rel)
		content, err := os.ReadFile(path)
		if err != nil || !strings.Contains(string(content), keyword) {
			continue
		}
		if isAtom && atom.FileIsDeprecated(path) {
			continue
		}
		results = append(results, SearchResult{
			FilePath:  rel,
			ChunkText: "Keyword match found.", // Grep mode doesn't provide chunks easily here
			Project:   projectName,
		})
	}
	return results, nil
}
