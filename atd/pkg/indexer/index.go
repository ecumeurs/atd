package indexer

import (
	"atd-tools/config"
	"atd-tools/pkg/exploration"
	"atd-tools/pkg/ollama"
	atdstore "atd-tools/pkg/store"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
)

type IndexReport struct {
	Text string
	// Left are the files that could not be indexed. The index holds what it
	// held of them before.
	Left []FileFailure
}

// FileFailure is one file that could not be indexed, and why.
type FileFailure struct {
	Path string
	Err  error
}

// embedWorkers is how many passages of a file are embedded at once.
const embedWorkers = 10

// probeText is embedded before anything is written: a model that cannot embed
// it embeds nothing.
const probeText = "atd index"

// sourceFile is a file to index, with the date it had when it was looked at.
type sourceFile struct {
	path    string
	relPath string
	modTime int64
}

// crawl is what was found to index.
type crawl struct {
	changed []sourceFile
	skipped int
	left    []FileFailure
}

// Index embeds the files under targetDir that changed since they were last
// stored. It fails, having written nothing, when nothing can be embedded; a
// file that cannot be indexed is in the report's Left.
//
// @spec-link [[mechanic_index_chunking]]
func Index(targetDir, dbPath, mode string) (*IndexReport, error) {
	wanted, err := modeFilter(mode)
	if err != nil {
		return nil, err
	}
	if _, err := ollama.ResolveProvider("embed"); err != nil {
		return nil, fmt.Errorf("indexing needs an embedding model (e.g. nomic-embed-text): %w", err)
	}

	stored, err := storedDates(dbPath)
	if err != nil {
		return nil, err
	}

	var output strings.Builder
	output.WriteString(fmt.Sprintf("Crawling %s (Using %s discovery method)...\n", targetDir, config.GetDiscoveryMethod()))
	found, err := changedFiles(targetDir, wanted, stored)
	if err != nil {
		return nil, err
	}

	var chunks, files int
	if len(found.changed) > 0 {
		var left []FileFailure
		chunks, left, err = indexFiles(dbPath, found.changed)
		if err != nil {
			return nil, err
		}
		files = len(found.changed) - len(left)
		found.left = append(found.left, left...)
		config.Log("atd-index", fmt.Sprintf("Indexed %d chunks", chunks))
	}

	output.WriteString(fmt.Sprintf("Indexed %d chunks across %d files (%d skipped unchanged)\n", chunks, files, found.skipped))
	return &IndexReport{Text: output.String(), Left: found.left}, nil
}

// modeFilter tells which files a mode indexes, atoms being the docs.
func modeFilter(mode string) (func(relPath string) bool, error) {
	code := func(relPath string) bool { return config.ActiveConfig.SupportedExtensions[filepath.Ext(relPath)] }
	switch mode {
	case "code":
		return code, nil
	case "docs":
		return isAtomPath, nil
	case "all":
		return func(relPath string) bool { return code(relPath) || isAtomPath(relPath) }, nil
	}
	return nil, fmt.Errorf("invalid mode: %s (must be code|docs|all)", mode)
}

func isAtomPath(path string) bool { return strings.HasSuffix(path, ".atom.md") }

// storedDates is the date each file of the index was stored with. A database
// that is not there holds none, and is not created.
func storedDates(dbPath string) (map[string]int64, error) {
	dates := make(map[string]int64)
	if _, err := os.Stat(dbPath); errors.Is(err, fs.ErrNotExist) {
		return dates, nil
	}
	store, err := atdstore.NewStore(dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open store: %w", err)
	}
	defer store.Close()

	entries, err := store.ListAll()
	if err != nil {
		return nil, fmt.Errorf("failed to list existing entries: %w", err)
	}
	for _, entry := range entries {
		dates[entry.AtomPath] = entry.Mtime
	}
	return dates, nil
}

// changedFiles sorts the files of the mode into those to index and those the
// index already holds at their date. A file no longer on disk is passed over.
func changedFiles(targetDir string, wanted func(string) bool, stored map[string]int64) (crawl, error) {
	var found crawl
	listed, err := exploration.NewExplorer(targetDir, config.DocsDir()).ListFiles()
	if err != nil {
		return found, fmt.Errorf("error discovering files: %w", err)
	}
	for _, relPath := range listed {
		if relPath == "" || !wanted(relPath) {
			continue
		}
		path := filepath.Join(targetDir, relPath)
		info, err := os.Stat(path)
		switch {
		case errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR):
		case err != nil:
			found.left = append(found.left, FileFailure{path, err})
		case info.IsDir():
		default:
			modTime := info.ModTime().Unix()
			if last, held := stored[path]; held && last == modTime {
				found.skipped++
				continue
			}
			found.changed = append(found.changed, sourceFile{path, relPath, modTime})
		}
	}
	return found, nil
}

// indexFiles stores each file that can be embedded whole, and returns the
// number of passages stored and the files left as they were. Nothing is
// written before the model has embedded something.
func indexFiles(dbPath string, files []sourceFile) (int, []FileFailure, error) {
	if _, err := ollama.QueryEmbed(probeText); err != nil {
		return 0, nil, fmt.Errorf("indexing needs an embedding model, and nothing was written: %w", err)
	}
	store, err := atdstore.NewStore(dbPath)
	if err != nil {
		return 0, nil, fmt.Errorf("failed to open store: %w", err)
	}
	defer store.Close()

	var chunks int
	var left []FileFailure
	for _, file := range files {
		n, err := indexFile(store, file)
		if err != nil {
			left = append(left, FileFailure{file.path, err})
			continue
		}
		chunks += n
	}
	return chunks, left, nil
}

// indexFile replaces the rows of one file, once all its passages are embedded.
func indexFile(store *atdstore.Store, file sourceFile) (int, error) {
	content, err := os.ReadFile(file.path)
	if err != nil {
		return 0, err
	}
	passages := splitPassages(file.relPath, string(content))
	vectors, err := embedPassages(passages)
	if err != nil {
		return 0, err
	}
	entries := make([]atdstore.IndexEntry, len(passages))
	for i, text := range passages {
		entries[i] = atdstore.IndexEntry{
			ChunkID:   generateChunkID(file.path, text),
			Embedding: vectors[i],
			Mtime:     file.modTime,
			Content:   text,
			AtomPath:  file.path,
		}
	}
	if err := store.ReplaceFile(file.path, entries); err != nil {
		return 0, err
	}
	return len(entries), nil
}

// splitPassages cuts an atom at its sections and code at its blank lines.
func splitPassages(relPath, content string) []string {
	separator, shortest, head := "\n\n", 21, "File: "+relPath+"\n"
	if isAtomPath(relPath) {
		separator, shortest, head = "## ", 1, head+"## "
	}
	var passages []string
	for _, c := range strings.Split(content, separator) {
		c = strings.TrimSpace(c)
		if len(c) >= shortest {
			passages = append(passages, splitChunkRecursive(head+c, 8000)...)
		}
	}
	return passages
}

// embedPassages returns one vector per passage, or how many could not be
// embedded and why the first of them could not.
func embedPassages(passages []string) ([][]float32, error) {
	vectors := make([][]float32, len(passages))
	failures := make([]error, len(passages))
	slots := make(chan struct{}, embedWorkers)
	var wg sync.WaitGroup
	for i, text := range passages {
		slots <- struct{}{}
		wg.Add(1)
		go func(i int, text string) {
			defer wg.Done()
			vectors[i], failures[i] = ollama.QueryEmbed(text)
			<-slots
		}(i, text)
	}
	wg.Wait()

	var first error
	var failed int
	for _, err := range failures {
		if err == nil {
			continue
		}
		if first == nil {
			first = err
		}
		failed++
	}
	if first != nil {
		return nil, fmt.Errorf("%d of %d passages not embedded: %w", failed, len(passages), first)
	}
	return vectors, nil
}

func splitChunkRecursive(text string, maxLength int) []string {
	if len(text) <= maxLength {
		return []string{text}
	}

	lines := strings.Split(text, "\n")
	if len(lines) > 1 {
		var chunks []string
		current := ""
		for _, line := range lines {
			if len(current)+len(line)+1 > maxLength {
				if current != "" {
					chunks = append(chunks, current)
				}
				if len(line) > maxLength {
					hardChunks := hardSplit(line, maxLength)
					chunks = append(chunks, hardChunks[:len(hardChunks)-1]...)
					current = hardChunks[len(hardChunks)-1]
				} else {
					current = line
				}
			} else {
				if current == "" {
					current = line
				} else {
					current += "\n" + line
				}
			}
		}
		if current != "" {
			chunks = append(chunks, current)
		}
		return chunks
	}

	return hardSplit(text, maxLength)
}

func hardSplit(text string, maxLength int) []string {
	var chunks []string
	for i := 0; i < len(text); i += maxLength {
		end := i + maxLength
		if end > len(text) {
			end = len(text)
		}
		chunks = append(chunks, text[i:end])
	}
	return chunks
}

func generateChunkID(path, content string) string {
	h := sha1.New()
	h.Write([]byte(path))
	h.Write([]byte(content))
	return hex.EncodeToString(h.Sum(nil))[:16]
}