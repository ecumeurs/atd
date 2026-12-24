package indexer

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"atd-tools/config"
	"atd-tools/pkg/exploration"
	"atd-tools/pkg/ollama"
	"atd-tools/pkg/store"
	"atd-tools/pkg/testutil/fakeprovider"
	"atd-tools/pkg/workspace"
)

// Vectors are fixed and the cosine math is real, so the ranking is decided by
// the fixtures alone.

// seedIndex creates a real sqlite index db at dbPath with one embedded
// chunk per entry.
func seedIndex(t *testing.T, dbPath string, entries []store.IndexEntry) {
	t.Helper()
	st, err := store.NewStore(dbPath)
	if err != nil {
		t.Fatalf("store.NewStore: %v", err)
	}
	defer st.Close()
	byFile := map[string][]store.IndexEntry{}
	for _, e := range entries {
		byFile[e.AtomPath] = append(byFile[e.AtomPath], e)
	}
	for path, of := range byFile {
		if err := st.ReplaceFile(path, of); err != nil {
			t.Fatalf("ReplaceFile(%s): %v", path, err)
		}
	}
}

// TestSemanticSearch_RankingWithFixedVectors pins the core embedding-mode
// contract: results come back ranked by cosine similarity to the query
// embedding, highest first, truncated to limit. Vectors are chosen so the
// ranking is unambiguous: query = (1,0,0); docs at decreasing similarity.
// @test-link [[mechanic_search_semantic]]
func TestSemanticSearch_RankingWithFixedVectors(t *testing.T) {
	fake := fakeprovider.InstallOllama(t)
	fake.SetEmbedTable(map[string][]float32{
		"zzfix query": {1, 0, 0},
	})

	dbPath := filepath.Join(t.TempDir(), "index.db")
	seedIndex(t, dbPath, []store.IndexEntry{
		{ChunkID: "c1", Content: "exact match", Embedding: []float32{1, 0, 0}, AtomPath: "docs/zzfix_exact.atom.md"},
		{ChunkID: "c2", Content: "close match", Embedding: []float32{0.9, 0.1, 0}, AtomPath: "docs/zzfix_close.atom.md"},
		{ChunkID: "c3", Content: "orthogonal", Embedding: []float32{0, 1, 0}, AtomPath: "docs/zzfix_far.atom.md"},
	})

	results, err := SemanticSearch("zzfix query", dbPath, 2, "all", "")
	if err != nil {
		t.Fatalf("SemanticSearch: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected limit=2 results, got %d", len(results))
	}
	if results[0].FilePath != "docs/zzfix_exact.atom.md" {
		t.Errorf("expected the identical vector to rank first, got %s (sim %.4f)", results[0].FilePath, results[0].Similarity)
	}
	if results[1].FilePath != "docs/zzfix_close.atom.md" {
		t.Errorf("expected the near vector second, got %s (sim %.4f)", results[1].FilePath, results[1].Similarity)
	}
	if !(results[0].Similarity > results[1].Similarity) {
		t.Errorf("similarities must be strictly ordered: %.4f then %.4f", results[0].Similarity, results[1].Similarity)
	}
	if results[0].Similarity < 0.999 {
		t.Errorf("identical vectors must score ~1.0, got %.4f", results[0].Similarity)
	}
}

// TestSemanticSearch_ScopeFilter pins the docs/code scope split: entries
// whose AtomPath ends in .atom.md are "docs", everything else is "code".
func TestSemanticSearch_ScopeFilter(t *testing.T) {
	fake := fakeprovider.InstallOllama(t)
	fake.SetEmbedTable(map[string][]float32{
		"zzfix query": {1, 0, 0},
	})

	dbPath := filepath.Join(t.TempDir(), "index.db")
	seedIndex(t, dbPath, []store.IndexEntry{
		{ChunkID: "d1", Content: "a doc", Embedding: []float32{1, 0, 0}, AtomPath: "docs/zzfix_doc.atom.md"},
		{ChunkID: "s1", Content: "some code", Embedding: []float32{1, 0, 0}, AtomPath: "src/zzfix_code.go"},
	})

	docs, err := SemanticSearch("zzfix query", dbPath, 10, "docs", "")
	if err != nil {
		t.Fatalf("SemanticSearch(docs): %v", err)
	}
	if len(docs) != 1 || docs[0].FilePath != "docs/zzfix_doc.atom.md" {
		t.Errorf("scope=docs must return only the atom entry, got %+v", docs)
	}

	code, err := SemanticSearch("zzfix query", dbPath, 10, "code", "")
	if err != nil {
		t.Fatalf("SemanticSearch(code): %v", err)
	}
	if len(code) != 1 || code[0].FilePath != "src/zzfix_code.go" {
		t.Errorf("scope=code must return only the code entry, got %+v", code)
	}
}

// TestSemanticSearch_MissingIndexIsLoud: a missing index db must yield ErrIndexMissing, never a silent
// empty result set.
func TestSemanticSearch_MissingIndexIsLoud(t *testing.T) {
	fake := fakeprovider.InstallOllama(t)
	fake.SetEmbedTable(map[string][]float32{"anything": {1}})

	_, err := SemanticSearch("anything", filepath.Join(t.TempDir(), "nonexistent.db"), 5, "all", "")
	if err == nil {
		t.Fatal("expected ErrIndexMissing for an absent index db, got nil")
	}
	if err != ErrIndexMissing {
		t.Errorf("expected ErrIndexMissing, got: %v", err)
	}
}

// TestSemanticSearch_EmptyIndexIsLoud: a present but empty index (schema
// exists, 0 rows) must also be ErrIndexMissing — not an empty success.
func TestSemanticSearch_EmptyIndexIsLoud(t *testing.T) {
	fake := fakeprovider.InstallOllama(t)
	fake.SetEmbedTable(map[string][]float32{"anything": {1}})

	dbPath := filepath.Join(t.TempDir(), "index.db")
	seedIndex(t, dbPath, nil) // creates schema, inserts nothing

	if _, err := os.Stat(dbPath); err != nil {
		t.Fatalf("expected db file to exist: %v", err)
	}

	_, err := SemanticSearch("anything", dbPath, 5, "all", "")
	if err != ErrIndexMissing {
		t.Errorf("expected ErrIndexMissing for an empty index, got: %v", err)
	}
}

// TestSemanticSearch_EmbedFailureIsLoud: if embedding the query itself
// fails (provider down mid-session), the search must error, not return an
// empty result.
func TestSemanticSearch_EmbedFailureIsLoud(t *testing.T) {
	fake := fakeprovider.InstallOllama(t)
	// Deliberately no vector for the query text: the fake embedder errors.
	fake.SetEmbedTable(map[string][]float32{})

	dbPath := filepath.Join(t.TempDir(), "index.db")
	seedIndex(t, dbPath, []store.IndexEntry{
		{ChunkID: "c1", Content: "x", Embedding: []float32{1}, AtomPath: "docs/zzfix.atom.md"},
	})

	_, err := SemanticSearch("unseeded query", dbPath, 5, "all", "")
	if err == nil {
		t.Fatal("expected an error when query embedding fails, got nil")
	}
}

// An empty vector ranks nothing: it is a failed embedding, not a query.
func TestSemanticSearch_EmptyVectorIsAFailedEmbedding(t *testing.T) {
	fake := fakeprovider.InstallOllama(t)
	fake.SetEmbedVector([]float32{})

	dbPath := filepath.Join(t.TempDir(), "index.db")
	seedIndex(t, dbPath, []store.IndexEntry{
		{ChunkID: "c1", Content: "x", Embedding: []float32{1}, AtomPath: "docs/zzfix.atom.md"},
	})

	results, err := SemanticSearch("a query", dbPath, 5, "all", "")
	var failed *EmbeddingError
	if !errors.As(err, &failed) {
		t.Errorf("want an EmbeddingError, got %v with %+v", err, results)
	}
}

// writeStatusAtom writes a minimal atom carrying the keyword zzdepkw.
func writeStatusAtom(t *testing.T, dir, id, status string) string {
	t.Helper()
	path := filepath.Join(dir, id+".atom.md")
	content := "---\nid: " + id + "\nstatus: " + status + "\nparents: []\n---\n\n# " + id + "\n\n## INTENT\nzzdepkw\n"
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

// @test-link [[specification_atd_atom_retirement]]
func TestSemanticSearchSkipsDeprecatedAtoms(t *testing.T) {
	dir := t.TempDir()
	live := writeStatusAtom(t, dir, "rule_live", "STABLE")
	old := writeStatusAtom(t, dir, "rule_old", "DEPRECATED")

	fake := fakeprovider.InstallOllama(t)
	fake.SetEmbedTable(map[string][]float32{"zzdep query": {1, 0, 0}})
	dbPath := filepath.Join(t.TempDir(), "index.db")
	seedIndex(t, dbPath, []store.IndexEntry{
		{ChunkID: "old", Content: "old", Embedding: []float32{1, 0, 0}, AtomPath: old},
		{ChunkID: "live", Content: "live", Embedding: []float32{0.9, 0.1, 0}, AtomPath: live},
	})
	results, err := SemanticSearch("zzdep query", dbPath, 1, "all", "")
	if err != nil {
		t.Fatalf("SemanticSearch: %v", err)
	}
	if len(results) != 1 || results[0].FilePath != live {
		t.Errorf("expected only the live atom within limit=1, got %+v", results)
	}
}

// A chunk whose file has since gone or changed is still returned, what used to
// be there being worth knowing, but it is marked stale.
func TestSemanticSearch_StaleIndexEntryIsMarkedStale(t *testing.T) {
	fake := fakeprovider.InstallOllama(t)
	fake.SetEmbedTable(map[string][]float32{
		"zzfix stale query": {1, 0, 0},
	})

	codeDir := t.TempDir()
	codeFile := filepath.Join(codeDir, "zzfix_bridge_start.go")
	liveContent := "func BridgeStart() { PropertyToString(effectiveKey) }"
	if err := os.WriteFile(codeFile, []byte(liveContent), 0644); err != nil {
		t.Fatalf("writing fixture source file: %v", err)
	}

	info, err := os.Stat(codeFile)
	if err != nil {
		t.Fatalf("stat fixture source file: %v", err)
	}

	dbPath := filepath.Join(t.TempDir(), "index.db")
	seedIndex(t, dbPath, []store.IndexEntry{
		{ChunkID: "c1", Mtime: info.ModTime().Unix(), Content: liveContent, Embedding: []float32{1, 0, 0}, AtomPath: codeFile},
	})

	before, err := SemanticSearch("zzfix stale query", dbPath, 5, "all", "")
	if err != nil {
		t.Fatalf("SemanticSearch (pre-delete): %v", err)
	}
	if len(before) != 1 || before[0].ChunkText != liveContent {
		t.Fatalf("expected the live chunk to be returned before deletion, got %+v", before)
	}
	if before[0].Stale {
		t.Fatalf("expected the unmodified, still-present chunk to be reported fresh (Stale=false), got Stale=true")
	}

	// The indexed expression is now deleted from disk — WITHOUT rebuilding
	// the index — exactly as in the report (an uncommitted refactor round
	// deleted the code; 'atd index' was never rerun before the next query).
	if err := os.Remove(codeFile); err != nil {
		t.Fatalf("removing fixture source file: %v", err)
	}

	after, err := SemanticSearch("zzfix stale query", dbPath, 5, "all", "")
	if err != nil {
		t.Fatalf("SemanticSearch (post-delete): %v", err)
	}
	// The vanished chunk is still returned — dropping it would lose
	// information a caller might still want ("here's what used to be
	// here") — but it must now be flagged as stale.
	if len(after) != 1 {
		t.Fatalf("expected the stale chunk to still be returned (got %d results)", len(after))
	}
	if after[0].ChunkText != liveContent {
		t.Fatalf("stale chunk text should be unchanged from the pre-deletion result, got %q", after[0].ChunkText)
	}
	if after[0].FilePath != codeFile {
		t.Fatalf("FilePath should be unchanged after deletion, got %q", after[0].FilePath)
	}
	if after[0].Similarity != before[0].Similarity {
		t.Fatalf("similarity score should be unchanged after the backing file vanished (%.4f -> %.4f)", before[0].Similarity, after[0].Similarity)
	}
	if !after[0].Stale {
		t.Fatalf("expected the result for a deleted backing file to be marked Stale=true, got Stale=false")
	}

	if _, err := os.Stat(codeFile); !os.IsNotExist(err) {
		t.Fatalf("test setup invariant broken: fixture file should be gone, stat err = %v", err)
	}
}

// twoProjectWorkspace is a workspace of two projects, indexed or not, made the
// active one. It returns the number of texts embedded.
func twoProjectWorkspace(t *testing.T, indexed ...string) *int {
	t.Helper()
	saved := config.Snapshot()
	t.Cleanup(func() { config.Restore(saved) })

	root := t.TempDir()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	fake := fakeprovider.InstallOllama(t)
	fake.SetEmbedVector([]float32{1, 0, 0})
	embedded := new(int)
	embed := ollama.Embed
	ollama.Embed = func(baseURL, model, text string, timeoutMs int) ([]float32, error) {
		*embedded++
		return embed(baseURL, model, text, timeoutMs)
	}
	t.Cleanup(func() { ollama.Embed = embed })

	for _, name := range []string{"project-a", "project-b"} {
		docs := filepath.Join(root, name, "docs")
		if err := os.MkdirAll(docs, 0755); err != nil {
			t.Fatal(err)
		}
		atomPath := writeStatusAtom(t, docs, "rule_"+strings.ReplaceAll(name, "-", "_"), "STABLE")
		for _, with := range indexed {
			if with != name {
				continue
			}
			dbPath := config.IndexDBPath(docs)
			if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
				t.Fatal(err)
			}
			seedIndex(t, dbPath, []store.IndexEntry{
				{ChunkID: name, Content: name, Embedding: []float32{1, 0, 0}, AtomPath: atomPath},
			})
		}
	}

	file := `{"workspace_name": "test-ws", "projects": [
		{"name": "project-a", "path": "./project-a"}, {"name": "project-b", "path": "./project-b"}]}`
	if err := os.WriteFile(filepath.Join(root, workspace.FileName), []byte(file), 0644); err != nil {
		t.Fatal(err)
	}
	config.Restore(config.Snapshot().Anchored(root, false))
	return embedded
}

func projectsOf(results []exploration.SearchResult) []string {
	var names []string
	for _, r := range results {
		names = append(names, r.Project)
	}
	slices.Sort(names)
	return slices.Compact(names)
}

func TestWorkspaceSearchFallsBackForAProjectWithoutAnIndex(t *testing.T) {
	twoProjectWorkspace(t, "project-a")

	answer, err := Search(SearchOptions{Query: "zzdepkw", Limit: 5, Workspace: true})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(answer.Notices) != 1 || !strings.Contains(answer.Notices[0], `"project-b"`) || answer.Literal {
		t.Errorf("want one notice, naming project-b, got literal=%v %q", answer.Literal, answer.Notices)
	}
	results := answer.Results
	if got := projectsOf(results); !slices.Equal(got, []string{"project-a", "project-b"}) {
		t.Errorf("want a result from each project, got %+v", results)
	}
}

func TestSearchRequiringAnEmbeddingEmbedsOnce(t *testing.T) {
	embedded := twoProjectWorkspace(t, "project-a", "project-b")

	answer, err := Search(SearchOptions{Query: "zz", Limit: 5, Workspace: true, RequireEmbedding: true})
	if err != nil || len(answer.Notices) != 0 {
		t.Fatalf("Search: %v, %+v", err, answer)
	}
	results := answer.Results
	if got := projectsOf(results); !slices.Equal(got, []string{"project-a", "project-b"}) {
		t.Errorf("want a result from each project, got %+v", results)
	}
	if *embedded != 1 {
		t.Errorf("want one embedding for the whole workspace, got %d", *embedded)
	}
}

func TestSearchRequiringAnEmbeddingReturnsItsError(t *testing.T) {
	twoProjectWorkspace(t)
	ollama.Embed = func(string, string, string, int) ([]float32, error) {
		return nil, errors.New("zz down")
	}

	for _, inWorkspace := range []bool{false, true} {
		results, err := Search(SearchOptions{Query: "zz", Workspace: inWorkspace, RequireEmbedding: true})
		var failed *EmbeddingError
		if !errors.As(err, &failed) || !strings.Contains(err.Error(), "zz down") {
			t.Errorf("workspace=%v: want the embedding's error, got %v with %+v", inWorkspace, err, results)
		}
	}
}

// @test-link [[service_atd_search]]
func TestSearchStandsInALiteralSearchForAFailedEmbedding(t *testing.T) {
	fake := fakeprovider.InstallOllama(t)
	fake.SetEmbedTable(map[string][]float32{})
	config.ActiveConfig.SupportedExtensions = map[string]bool{".go": true}
	root := t.TempDir()
	for _, name := range []string{"a.go", "b.go"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte("// zzdepkw\n"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	writeStatusAtom(t, root, "rule_live", "STABLE")
	dbPath := filepath.Join(t.TempDir(), "index.db")
	seedIndex(t, dbPath, []store.IndexEntry{{ChunkID: "c", Content: "c", Embedding: []float32{1}, AtomPath: "a.go"}})

	for _, c := range []struct {
		scope string
		limit int
		want  []string
	}{
		{"all", 5, []string{"a.go", "b.go", "rule_live.atom.md"}},
		{"code", 5, []string{"a.go", "b.go"}},
		{"docs", 5, []string{"rule_live.atom.md"}},
		{"all", 1, []string{"a.go"}},
		{"docs", 0, nil},
	} {
		answer, err := Search(SearchOptions{Query: "zzdepkw", DBPath: dbPath, Root: root, Scope: c.scope, Limit: c.limit})
		if err != nil || !answer.Literal || len(answer.Notices) != 1 {
			t.Fatalf("scope=%s limit=%d: %+v, %v", c.scope, c.limit, answer, err)
		}
		var got []string
		for _, r := range answer.Results {
			got = append(got, r.FilePath)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("scope=%s limit=%d: %q, want %q", c.scope, c.limit, got, c.want)
		}
	}

	// An index with nothing in it is no index: nothing stands in for it.
	empty := filepath.Join(t.TempDir(), "empty.db")
	seedIndex(t, empty, nil)
	results, err := Search(SearchOptions{Query: "zzdepkw", DBPath: empty, Root: root, Limit: 5})
	if !errors.Is(err, ErrIndexMissing) || results != nil {
		t.Errorf("empty index: %+v, %v", results, err)
	}
}
