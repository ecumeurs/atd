package indexer

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"

	"atd-tools/config"
	"atd-tools/pkg/ollama"
	"atd-tools/pkg/store"
	"atd-tools/pkg/testutil/fakeprovider"
)

// indexed is a project of source files, its index, and a model that fails for
// every text holding failOn.
type indexed struct {
	t      *testing.T
	root   string
	db     string
	texts  atomic.Int32
	failOn string
}

func newIndexed(t *testing.T) *indexed {
	t.Helper()
	p := &indexed{t: t, root: t.TempDir(), db: filepath.Join(t.TempDir(), "cache", "index.db")}
	t.Setenv("HOME", t.TempDir())
	fakeprovider.InstallOllama(t)
	config.ActiveConfig.SupportedExtensions = map[string]bool{".go": true}
	config.ActiveConfig.Logging.LogPath = ""
	ollama.Embed = func(_, _, text string, _ int) ([]float32, error) {
		p.texts.Add(1)
		if p.failOn != "" && strings.Contains(text, p.failOn) {
			return nil, errors.New("zz out of memory")
		}
		return []float32{1, 0, 0}, nil
	}
	return p
}

// write gives a file one passage per name, and a date of its own.
func (p *indexed) write(rel string, age time.Duration, names ...string) {
	p.t.Helper()
	var content []string
	for _, n := range names {
		content = append(content, "// a passage long enough to keep: "+n)
	}
	path := filepath.Join(p.root, rel)
	if err := os.WriteFile(path, []byte(strings.Join(content, "\n\n")), 0o644); err != nil {
		p.t.Fatal(err)
	}
	date := time.Now().Add(-age)
	if err := os.Chtimes(path, date, date); err != nil {
		p.t.Fatal(err)
	}
}

func (p *indexed) index() *IndexReport {
	p.t.Helper()
	report, err := Index(p.root, p.db, "code")
	if err != nil {
		p.t.Fatalf("Index: %v", err)
	}
	return report
}

// rows are the stored passages of each file, by name and date.
func (p *indexed) rows() map[string][]string {
	p.t.Helper()
	st, err := store.NewStore(p.db)
	if err != nil {
		p.t.Fatal(err)
	}
	defer st.Close()
	entries, err := st.ListAll()
	if err != nil {
		p.t.Fatal(err)
	}
	found := map[string][]string{}
	for _, e := range entries {
		rel := filepath.Base(e.AtomPath)
		name := e.Content[strings.LastIndex(e.Content, " ")+1:]
		found[rel] = append(found[rel], fmt.Sprintf("%s@%d", name, e.Mtime))
	}
	for _, r := range found {
		slices.Sort(r)
	}
	return found
}

func names(rows []string) []string {
	var out []string
	for _, r := range rows {
		name, _, _ := strings.Cut(r, "@")
		out = append(out, name)
	}
	return out
}

func leftNames(report *IndexReport) []string {
	var out []string
	for _, f := range report.Left {
		out = append(out, filepath.Base(f.Path))
	}
	slices.Sort(out)
	return out
}

// @test-link [[mechanic_index_chunking]]
func TestIndexKeepsTheOldRowsOfAFileItCannotFinish(t *testing.T) {
	p := newIndexed(t)
	p.write("a.go", 2*time.Hour, "one", "two")
	p.write("b.go", 2*time.Hour, "three")
	p.index()
	before := p.rows()

	p.write("a.go", time.Hour, "four", "zzfail", "five")
	p.write("b.go", time.Hour, "six")
	p.failOn = "zzfail"
	report := p.index()

	if got := leftNames(report); !slices.Equal(got, []string{"a.go"}) {
		t.Fatalf("left %q, want a.go", got)
	}
	if err := report.Left[0].Err; !strings.Contains(err.Error(), "zz out of memory") || !strings.Contains(err.Error(), "fake-embed") {
		t.Errorf("the reason names neither the model nor its error: %v", err)
	}
	if !strings.Contains(report.Text, "Indexed 1 chunks across 1 files (0 skipped unchanged)") {
		t.Errorf("only the complete file counts:\n%s", report.Text)
	}
	after := p.rows()
	if !slices.Equal(after["a.go"], before["a.go"]) {
		t.Errorf("a.go holds %q, want its old %q", after["a.go"], before["a.go"])
	}
	if got := names(after["b.go"]); !slices.Equal(got, []string{"six"}) {
		t.Errorf("b.go holds %q", got)
	}

	p.failOn = ""
	if report = p.index(); len(report.Left) != 0 {
		t.Fatalf("a healthy run left %+v", report.Left)
	}
	if got := names(p.rows()["a.go"]); !slices.Equal(got, []string{"five", "four", "zzfail"}) {
		t.Errorf("a.go holds %q", got)
	}
}

// @test-link [[mechanic_index_schema]]
func TestIndexKeepsTheOldRowsOfAFileItCannotWrite(t *testing.T) {
	p := newIndexed(t)
	p.write("a.go", 2*time.Hour, "one", "two")
	p.index()
	before := p.rows()
	st, err := store.NewStore(p.db)
	if err != nil {
		t.Fatal(err)
	}
	_, err = st.DB().Exec(`CREATE TRIGGER zz_fail BEFORE INSERT ON atom_index
		WHEN NEW.content LIKE '%zzboom' BEGIN SELECT RAISE(ABORT, 'zz disk full'); END`)
	st.Close()
	if err != nil {
		t.Fatal(err)
	}

	p.write("a.go", time.Hour, "three", "zzboom")
	p.write("b.go", time.Hour, "four")
	report := p.index()

	if got := leftNames(report); !slices.Equal(got, []string{"a.go"}) {
		t.Fatalf("left %q, want a.go", got)
	}
	after := p.rows()
	if !slices.Equal(after["a.go"], before["a.go"]) {
		t.Errorf("a.go holds %q, want its old %q", after["a.go"], before["a.go"])
	}
	if got := names(after["b.go"]); !slices.Equal(got, []string{"four"}) {
		t.Errorf("b.go holds %q", got)
	}
}

// @test-link [[service_atd_index]]
func TestIndexLeavesAFileItCannotReadAndPassesOverAMissingOne(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads every file")
	}
	p := newIndexed(t)
	p.write("a.go", 2*time.Hour, "one")
	p.index()
	before := p.rows()

	p.write("a.go", time.Hour, "two")
	if err := os.Chmod(filepath.Join(p.root, "a.go"), 0); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("nowhere", filepath.Join(p.root, "gone.go")); err != nil {
		t.Fatal(err)
	}
	report := p.index()

	if got := leftNames(report); !slices.Equal(got, []string{"a.go"}) {
		t.Errorf("left %q, want a.go", got)
	}
	if after := p.rows(); !slices.Equal(after["a.go"], before["a.go"]) {
		t.Errorf("a.go holds %q, want its old %q", after["a.go"], before["a.go"])
	}
}

// @test-link [[service_atd_index]]
func TestIndexWithNothingToIndexEmbedsAndWritesNothing(t *testing.T) {
	p := newIndexed(t)
	p.failOn = "" // the model is healthy and still not asked

	report := p.index()

	if n := p.texts.Load(); n != 0 {
		t.Errorf("%d texts embedded", n)
	}
	if _, err := os.Stat(filepath.Dir(p.db)); !os.IsNotExist(err) {
		t.Errorf("the index was created: %v", err)
	}
	if !strings.Contains(report.Text, "Indexed 0 chunks across 0 files (0 skipped unchanged)") {
		t.Errorf("report:\n%s", report.Text)
	}
}

// @test-link [[service_atd_index]]
func TestIndexWritesNothingWhenNothingEmbeds(t *testing.T) {
	p := newIndexed(t)
	p.write("a.go", time.Hour, "one")
	ollama.Embed = func(string, string, string, int) ([]float32, error) { return []float32{}, nil }

	_, err := Index(p.root, p.db, "code")

	if err == nil || !strings.Contains(err.Error(), "fake-embed") {
		t.Errorf("want a failure naming fake-embed, got %v", err)
	}
	if _, err := os.Stat(filepath.Dir(p.db)); !os.IsNotExist(err) {
		t.Errorf("the index was created: %v", err)
	}
}

func TestIndexRefusesAnUnknownMode(t *testing.T) {
	p := newIndexed(t)

	_, err := Index(p.root, p.db, "zz")

	if err == nil || !strings.Contains(err.Error(), "invalid mode: zz") {
		t.Errorf("want the mode refused, got %v", err)
	}
}

// refuseLonger makes the model refuse, for its length, every text of more than
// limit bytes.
func (p *indexed) refuseLonger(limit int) {
	ollama.Embed = func(_, _, text string, _ int) ([]float32, error) {
		p.texts.Add(1)
		if len(text) > limit {
			return nil, fmt.Errorf("zz refused: %w", ollama.ErrTooLong)
		}
		return []float32{1, 0, 0}, nil
	}
}

// contents are the stored passages of the index, in the order stored.
func (p *indexed) contents() []string {
	p.t.Helper()
	st, err := store.NewStore(p.db)
	if err != nil {
		p.t.Fatal(err)
	}
	defer st.Close()
	entries, err := st.ListAll()
	if err != nil {
		p.t.Fatal(err)
	}
	var found []string
	for _, e := range entries {
		found = append(found, e.Content)
	}
	return found
}

// @test-link [[mechanic_index_chunking]]
func TestIndexCutsAPassageTooLongForTheModel(t *testing.T) {
	var lines []string
	for i := range 60 {
		lines = append(lines, fmt.Sprintf("| row %02d | a cell of the table |", i))
	}
	for name, content := range map[string]string{
		"lines":     strings.Join(lines, "\n"),
		"multibyte": strings.Repeat("é€𝄞x", 200),
	} {
		t.Run(name, func(t *testing.T) {
			p := newIndexed(t)
			if err := os.WriteFile(filepath.Join(p.root, "big.go"), []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
			p.refuseLonger(300)

			if report := p.index(); len(report.Left) != 0 {
				t.Fatalf("left %+v", report.Left)
			}
			parts := p.contents()
			if got, want := strings.Join(parts, ""), "File: big.go\n"+content; got != want {
				t.Errorf("the parts give back\n%q\nwant\n%q", got, want)
			}
			for i, part := range parts {
				if len(part) > 300 || !utf8.ValidString(part) {
					t.Errorf("part %d: %d bytes, %q", i, len(part), part)
				}
				if name == "lines" && i < len(parts)-1 && !strings.HasSuffix(part, "\n") {
					t.Errorf("part %d is not cut at a line break: %q", i, part)
				}
			}
		})
	}
}

// @test-link [[mechanic_index_chunking]]
func TestIndexLeavesAFileRefusedAtTheFloor(t *testing.T) {
	p := newIndexed(t)
	if err := os.WriteFile(filepath.Join(p.root, "big.go"), []byte(strings.Repeat("dense ", 1000)), 0o644); err != nil {
		t.Fatal(err)
	}
	// The probe passes, and nothing of the file does.
	p.refuseLonger(len(probeText))

	report := p.index()

	if got := leftNames(report); !slices.Equal(got, []string{"big.go"}) {
		t.Fatalf("left %q, want big.go", got)
	}
	if err := report.Left[0].Err; !errors.Is(err, ollama.ErrTooLong) || !strings.Contains(err.Error(), "fake-embed") {
		t.Errorf("reason: %v", err)
	}
	// The probe, then one branch of halves down to the floor.
	if n := p.texts.Load(); n < 3 || n > 8 {
		t.Errorf("%d texts embedded", n)
	}
	if rows := p.contents(); len(rows) != 0 {
		t.Errorf("stored %q", rows)
	}
}

// @test-link [[mechanic_index_chunking]]
func TestIndexCutsNothingForAnotherFailure(t *testing.T) {
	for name, answer := range map[string]func() ([]float32, error){
		"error":        func() ([]float32, error) { return nil, errors.New("zz server gone") },
		"empty vector": func() ([]float32, error) { return nil, nil },
	} {
		t.Run(name, func(t *testing.T) {
			p := newIndexed(t)
			if err := os.WriteFile(filepath.Join(p.root, "big.go"), []byte(strings.Repeat("dense ", 1000)), 0o644); err != nil {
				t.Fatal(err)
			}
			ollama.Embed = func(_, _, text string, _ int) ([]float32, error) {
				p.texts.Add(1)
				if text == probeText {
					return []float32{1}, nil
				}
				return answer()
			}

			if got := leftNames(p.index()); !slices.Equal(got, []string{"big.go"}) {
				t.Errorf("left %q, want big.go", got)
			}
			if n := p.texts.Load(); n != 2 {
				t.Errorf("%d texts embedded, want the probe and the passage", n)
			}
		})
	}
}

func TestHardSplitSplitsNoCharacter(t *testing.T) {
	text := strings.Repeat("é€𝄞x", 50)
	for limit := 4; limit < 20; limit++ {
		parts := hardSplit(text, limit)
		if got := strings.Join(parts, ""); got != text {
			t.Fatalf("limit %d: the parts give back %q", limit, got)
		}
		for _, part := range parts {
			if len(part) > limit || !utf8.ValidString(part) {
				t.Fatalf("limit %d: part %q", limit, part)
			}
		}
	}
}
