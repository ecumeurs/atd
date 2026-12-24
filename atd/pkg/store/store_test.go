package store

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func setupTestDB(t *testing.T) (*Store, string) {
	t.Helper()

	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	store, err := NewStore(dbPath)
	if err != nil {
		t.Fatalf("failed to create test store: %v", err)
	}

	return store, dbPath
}

// seed stores one entry as the whole of its file.
func seed(t *testing.T, s *Store, entry IndexEntry) {
	t.Helper()
	if err := s.ReplaceFile(entry.AtomPath, []IndexEntry{entry}); err != nil {
		t.Fatalf("failed to store %s: %v", entry.ChunkID, err)
	}
}

func TestNewStore(t *testing.T) {
	store, dbPath := setupTestDB(t)
	defer store.Close()

	if store == nil {
		t.Fatal("store is nil")
	}

	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		t.Fatal("database file was not created")
	}
}

func TestPutAndGetEmbedding(t *testing.T) {
	store, _ := setupTestDB(t)
	defer store.Close()

	embedding := []float32{0.1, 0.2, 0.3}

	err := store.ReplaceFile("path/to/atom.md", []IndexEntry{{
		ChunkID:   "chunk1",
		Embedding: embedding,
		Mtime:     12345,
		Content:   "test content",
		AtomID:    "atom1",
		AtomPath:  "path/to/atom.md",
	}})
	if err != nil {
		t.Fatalf("failed to put embedding: %v", err)
	}

	retrieved, err := store.GetEmbedding("chunk1")
	if err != nil {
		t.Fatalf("failed to get embedding: %v", err)
	}

	if retrieved == nil {
		t.Fatal("retrieved embedding is nil")
	}

	if len(retrieved.Embedding) != len(embedding) {
		t.Fatalf("embedding length mismatch: got %d, want %d", len(retrieved.Embedding), len(embedding))
	}

	for i := range embedding {
		if retrieved.Embedding[i] != embedding[i] {
			t.Errorf("embedding value mismatch at index %d: got %f, want %f", i, retrieved.Embedding[i], embedding[i])
		}
	}
}

func TestDeleteAll(t *testing.T) {
	store, _ := setupTestDB(t)
	defer store.Close()

	embedding := []float32{0.1, 0.2, 0.3}
	seed(t, store, IndexEntry{ChunkID: "chunk1", Embedding: embedding, Mtime: 12345, Content: "content1", AtomID: "atom1", AtomPath: "path1"})
	seed(t, store, IndexEntry{ChunkID: "chunk2", Embedding: embedding, Mtime: 12346, Content: "content2", AtomID: "atom2", AtomPath: "path2"})

	err := store.DeleteAll()
	if err != nil {
		t.Fatalf("failed to delete all: %v", err)
	}

	entries, err := store.ListAll()
	if err != nil {
		t.Fatalf("failed to list entries: %v", err)
	}

	if len(entries) != 0 {
		t.Errorf("expected 0 entries after delete, got %d", len(entries))
	}
}

func TestListAll(t *testing.T) {
	store, _ := setupTestDB(t)
	defer store.Close()

	embedding := []float32{0.1, 0.2, 0.3}
	seed(t, store, IndexEntry{ChunkID: "chunk1", Embedding: embedding, Mtime: 12345, Content: "content1", AtomID: "atom1", AtomPath: "path1"})
	seed(t, store, IndexEntry{ChunkID: "chunk2", Embedding: embedding, Mtime: 12346, Content: "content2", AtomID: "atom2", AtomPath: "path2"})

	entries, err := store.ListAll()
	if err != nil {
		t.Fatalf("failed to list entries: %v", err)
	}

	if len(entries) != 2 {
		t.Errorf("expected 2 entries, got %d", len(entries))
	}
}

func TestGetEmbeddingNotFound(t *testing.T) {
	store, _ := setupTestDB(t)
	defer store.Close()

	embedding, err := store.GetEmbedding("nonexistent")
	if err != nil {
		t.Fatalf("failed to get embedding: %v", err)
	}

	if embedding != nil {
		t.Error("expected nil for nonexistent embedding")
	}
}

// rows returns the stored contents of one file, sorted.
func rows(t *testing.T, s *Store, path string) []string {
	t.Helper()
	entries, err := s.ListAll()
	if err != nil {
		t.Fatalf("failed to list entries: %v", err)
	}
	var found []string
	for _, e := range entries {
		if e.AtomPath == path {
			found = append(found, fmt.Sprintf("%s@%d", e.Content, e.Mtime))
		}
	}
	slices.Sort(found)
	return found
}

// passages are the entries of one file, one per content, at one date.
func passages(path string, mtime int64, contents ...string) []IndexEntry {
	var entries []IndexEntry
	for _, c := range contents {
		entries = append(entries, IndexEntry{
			ChunkID: path + ":" + c, Content: c, Mtime: mtime, Embedding: []float32{1}, AtomPath: path,
		})
	}
	return entries
}

// @test-link [[mechanic_index_schema]]
func TestReplaceFile(t *testing.T) {
	store, _ := setupTestDB(t)
	defer store.Close()
	replace := func(path string, entries []IndexEntry) {
		t.Helper()
		if err := store.ReplaceFile(path, entries); err != nil {
			t.Fatalf("ReplaceFile(%s): %v", path, err)
		}
	}
	want := func(path string, contents ...string) {
		t.Helper()
		if got := rows(t, store, path); !slices.Equal(got, contents) {
			t.Errorf("%s holds %q, want %q", path, got, contents)
		}
	}

	replace("a", passages("a", 1, "old one", "old two"))
	replace("b", passages("b", 1, "kept"))
	// Two identical passages of a file share an ID.
	replace("a", passages("a", 2, "new", "new"))
	want("a", "new@2")
	want("b", "kept@1")

	replace("a", nil)
	want("a")
	want("b", "kept@1")
}

// @test-link [[mechanic_index_schema]]
func TestReplaceFileThatFailsHalfwayKeepsTheOldRows(t *testing.T) {
	store, _ := setupTestDB(t)
	defer store.Close()
	if err := store.ReplaceFile("a", passages("a", 1, "old one", "old two")); err != nil {
		t.Fatal(err)
	}
	if _, err := store.DB().Exec(`CREATE TRIGGER zz_fail BEFORE INSERT ON atom_index
		WHEN NEW.content = 'zz boom' BEGIN SELECT RAISE(ABORT, 'zz disk full'); END`); err != nil {
		t.Fatal(err)
	}

	err := store.ReplaceFile("a", passages("a", 2, "new", "zz boom", "newer"))

	if err == nil || !strings.Contains(err.Error(), "zz disk full") {
		t.Errorf("want the write's error, got %v", err)
	}
	if got, want := rows(t, store, "a"), []string{"old one@1", "old two@1"}; !slices.Equal(got, want) {
		t.Errorf("a holds %q, want %q", got, want)
	}
}
