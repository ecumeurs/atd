package indexer

import (
	"errors"
	"fmt"
	"os"

	"sort"
	"strings"

	"atd-tools/config"
	"atd-tools/pkg/atom"
	"atd-tools/pkg/cosine"
	"atd-tools/pkg/exploration"
	"atd-tools/pkg/ollama"
	"atd-tools/pkg/store"
	"atd-tools/pkg/workspace"
)

// ErrIndexMissing indicates the semantic index for a project has not been
// built (db file absent), is missing its schema (no atom_index table), or
// is present but empty (0 rows). Callers must surface this loudly instead
// of silently falling back to a grep search, since a missing index is a
// setup problem the user can fix by running 'atd index'.
var ErrIndexMissing = errors.New("no semantic index found for this project — run 'atd index' first")

// EmbeddingError is the failure to embed a query, when the caller refused the
// literal search that would otherwise stand in.
type EmbeddingError struct{ Err error }

func (e *EmbeddingError) Error() string { return fmt.Sprintf("failed to embed query: %v", e.Err) }

func (e *EmbeddingError) Unwrap() error { return e.Err }

type SearchOptions struct {
	Query  string
	DBPath string
	Limit  int
	Scope  string
	// Root is where the literal search that stands in for a failed one looks.
	Root string
	// Workspace searches every listed project of the workspace around the current
	// project, when there is one.
	Workspace bool
	// RequireEmbedding embeds the query once, before anything is searched, and
	// returns an *EmbeddingError instead of falling back.
	RequireEmbedding bool
}

// Answer is what a search found.
type Answer struct {
	Results []exploration.SearchResult
	// Literal tells that the results are those of the literal search standing in
	// for the semantic one. Of a workspace, only some projects' may be: the
	// notices name them.
	Literal bool
	// Notices are for the user, one line each: what the search did instead of
	// what was asked.
	Notices []string
}

type embedder func(text string) ([]float32, error)

// Search finds the indexed chunks nearest to the query.
func Search(opts SearchOptions) (*Answer, error) {
	cfg := config.Snapshot()

	embed := embedder(ollama.QueryEmbed)
	if opts.RequireEmbedding {
		vector, err := ollama.QueryEmbed(opts.Query)
		if err != nil {
			return nil, &EmbeddingError{err}
		}
		embed = func(string) ([]float32, error) { return vector, nil }
	}

	if opts.Workspace {
		current, err := workspace.Current()
		if err != nil {
			return nil, err
		}
		projects, err := current.Workspace.Listed()
		if err != nil {
			return nil, err
		}
		if len(projects) > 0 {
			return searchProjects(opts, projects, embed)
		}
	}
	if opts.Query == "" {
		return nil, fmt.Errorf("the query is empty")
	}

	results, err := semanticSearch(embed, opts.Query, opts.DBPath, opts.Limit, opts.Scope, "")
	// Only a failed embedding has a stand-in: a missing or unreadable index
	// is a setup problem the caller has to hear about.
	var unembedded *EmbeddingError
	if errors.As(err, &unembedded) {
		notice := fmt.Sprintf("Notice: semantic search unavailable (%v) — falling back to keyword search", err)
		if results, err = literalSearch(opts, &cfg); err != nil {
			return nil, err
		}
		return &Answer{Results: results, Literal: true, Notices: []string{notice}}, nil
	}
	if err != nil {
		return nil, err
	}
	return &Answer{Results: results}, nil
}

// literalSearch looks for the query's text in the files under opts.Root, held
// to the same scope and limit as the semantic search it stands in for.
// @spec-link [[service_atd_search]]
func literalSearch(opts SearchOptions, cfg *config.Config) ([]exploration.SearchResult, error) {
	found, err := exploration.GrepSearchWithConfig(opts.Query, opts.Root, "", cfg)
	if err != nil {
		return nil, err
	}
	var results []exploration.SearchResult
	for _, r := range found {
		if len(results) == opts.Limit {
			break
		}
		if inScope(strings.HasSuffix(r.FilePath, ".atom.md"), opts.Scope) {
			results = append(results, r)
		}
	}
	return results, nil
}

// inScope reports whether --scope admits a file: atoms are the docs.
func inScope(isAtom bool, scope string) bool {
	switch scope {
	case "code":
		return !isAtom
	case "docs":
		return isAtom
	}
	return true
}

func searchProjects(opts SearchOptions, projects []*workspace.Project, embed embedder) (*Answer, error) {
	var allResults []exploration.SearchResult
	answer := &Answer{}
	for _, p := range projects {
		results, err := semanticSearch(embed, opts.Query, config.IndexDBPath(p.DocsDir), opts.Limit, opts.Scope, p.Name)
		if err != nil {
			// Not every project is guaranteed to have an index: the search goes
			// on without this one's, and says so.
			answer.Notices = append(answer.Notices,
				fmt.Sprintf("Notice: semantic search unavailable for project %q (%v) — falling back to keyword search", p.Name, err))
			if results, err = exploration.GrepSearchWithConfig(opts.Query, p.DocsDir, p.Name, &p.Settings); err != nil {
				return nil, err
			}
		}
		allResults = append(allResults, results...)
	}

	// Sort by similarity and limit
	sort.Slice(allResults, func(i, j int) bool {
		return allResults[i].Similarity > allResults[j].Similarity
	})

	if len(allResults) > opts.Limit && opts.Limit > 0 {
		allResults = allResults[:opts.Limit]
	}

	answer.Results = allResults
	return answer, nil
}

// isStaleEntry reports whether an indexed chunk no longer matches the live
// state of the file it was indexed from: the file is gone, or its current
// mtime doesn't match the mtime recorded at index time (Index sets
// entry.Mtime to info.ModTime().Unix()). Either case means the chunk's
// content may no longer exist in the working tree at all, so results must not
// be presented as indistinguishable from a fresh hit.
func isStaleEntry(entry store.IndexEntry) bool {
	info, err := os.Stat(entry.AtomPath)
	if err != nil {
		return true
	}
	return info.ModTime().Unix() != entry.Mtime
}

// SemanticSearch ranks one index's chunks by their similarity to the query.
func SemanticSearch(query, dbPath string, limit int, scope, projectName string) ([]exploration.SearchResult, error) {
	return semanticSearch(ollama.QueryEmbed, query, dbPath, limit, scope, projectName)
}

// @spec-link [[mechanic_search_semantic]]
func semanticSearch(embed embedder, query, dbPath string, limit int, scope, projectName string) ([]exploration.SearchResult, error) {
	if _, err := os.Stat(dbPath); err != nil {
		if os.IsNotExist(err) {
			return nil, ErrIndexMissing
		}
		return nil, fmt.Errorf("failed to access index db %s: %v", dbPath, err)
	}

	// Read before embedding: an index that holds nothing is reported as such
	// even when the embedding would fail.
	entries, err := indexEntries(dbPath)
	if err != nil {
		return nil, err
	}

	queryEmb, err := embed(query)
	if err != nil {
		return nil, &EmbeddingError{err}
	}

	results := rank(entries, queryEmb, scope, projectName)

	max := limit
	if len(results) < max {
		max = len(results)
	}
	return results[:max], nil
}

// indexEntries reads the whole index, ErrIndexMissing when it holds nothing.
func indexEntries(dbPath string) ([]store.IndexEntry, error) {
	str, err := store.NewStore(dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open store: %v", err)
	}
	defer str.Close()

	entries, err := str.ListAll()
	if err != nil {
		if strings.Contains(err.Error(), "no such table") {
			return nil, ErrIndexMissing
		}
		return nil, fmt.Errorf("failed to query DB: %v (Did you run 'atd index'?)", err)
	}

	if len(entries) == 0 {
		return nil, ErrIndexMissing
	}
	return entries, nil
}

// rank scores the entries the scope admits, nearest first.
func rank(entries []store.IndexEntry, queryEmb []float32, scope, projectName string) []exploration.SearchResult {
	var results []exploration.SearchResult
	// DEPRECATED atoms are retired: their chunks are left out of results.
	// @spec-link [[specification_atd_atom_retirement]]
	deprecated := map[string]bool{}
	for _, entry := range entries {
		isAtom := strings.HasSuffix(entry.AtomPath, ".atom.md")
		if isAtom {
			dep, seen := deprecated[entry.AtomPath]
			if !seen {
				dep = atom.FileIsDeprecated(entry.AtomPath)
				deprecated[entry.AtomPath] = dep
			}
			if dep {
				continue
			}
		}
		if !inScope(isAtom, scope) {
			continue
		}

		results = append(results, exploration.SearchResult{
			FilePath:   entry.AtomPath,
			ChunkText:  entry.Content,
			Similarity: cosine.Similarity(queryEmb, entry.Embedding),
			Project:    projectName,
			Stale:      isStaleEntry(entry),
		})
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Similarity > results[j].Similarity
	})
	return results
}
