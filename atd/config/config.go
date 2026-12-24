package config

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"
)

// mu guards every read and write of ActiveConfig below. ActiveConfig is a
// package-level global that tests reload/restore concurrently under
// t.Parallel() (see pkg/testutil's configMu, which serializes the
// load-then-invoke critical section for its own Sandbox/Run helpers) and
// that production code paths (CLI commands) can also
// touch from more than one goroutine. Every exported function that reads or
// writes ActiveConfig takes this lock for the duration of that access; nothing
// below calls another locking function while already holding mu, to avoid
// self-deadlock on the non-reentrant RWMutex.
var mu sync.RWMutex

var ActiveConfig Config

type DiscoveryMethod string

const (
	DiscoveryMethodWalk   = "walk"
	DiscoveryMethodGit    = "git-ls-files"
	DiscoveryMethodHybrid = "hybrid"
)

// @spec-link [[specification_atd_config]]
type Config struct {
	DocsDir                 string          `json:"docs_dir,omitempty"`
	CodePaths               []string        `json:"code_paths,omitempty"`
	SupportedExtensions     map[string]bool `json:"supported_extensions,omitempty"`
	DiscoveryMethod         DiscoveryMethod `json:"discovery_method,omitempty"`
	OrphanExcludedTypes     map[string]bool `json:"orphan_excluded_types,omitempty"`
	HierarchicalOrphanCheck bool            `json:"hierarchical_orphan_check,omitempty"`
	BusinessLayerException  bool            `json:"business_layer_exception,omitempty"`
	GitignorePatterns       []string        `json:"gitignore_patterns,omitempty"`
	MaxDepth                int             `json:"max_depth,omitempty"`
	// E2EPaths lists extra paths (directories, or patterns matched against
	// a path or one of its segments) whose tests are end-to-end tests, on
	// top of the built-in conventions (an e2e/ directory, *.e2e.*, a file
	// importing Playwright or Cypress).
	E2EPaths []string `json:"e2e_paths,omitempty"`

	// Legacy fields for backward compatibility
	DocsPath string        `json:"docs_path,omitempty"`
	Model    string        `json:"model"` // kept for backward compat
	Logging  LoggingConfig `json:"logging"`
	LLM      LLMConfig     `json:"llm"`

	// Internal tracking
	loadedFromDir string
	// loadedFromFallback is true when the root is neither the directory of an
	// .atd nor a listed project, but only the best that could be found.
	// Operations that rewrite files under the root refuse to trust it.
	loadedFromFallback bool
	DocsDirOverride    string `json:"docs_dir_override,omitempty"`
}

// configAlias has the same fields as Config (including the json tags above)
// but none of Config's methods, so it can be used as an UnmarshalJSON target
// without recursing back into Config.UnmarshalJSON.
type configAlias Config

// legacyPascalCaseAliases maps the historical, untagged Go field names this
// struct used to expose to the snake_case tag each now carries. Older .atd
// files — including any written back by marshalling ActiveConfig verbatim —
// used these PascalCase keys because the fields had no json tag at all, so encoding/json fell
// back to matching the literal Go field name. That silently dropped any
// snake_case key a human wrote by hand for the same field (see
// atd_known_defects_backlog memory). UnmarshalJSON below accepts both
// casings so existing PascalCase files keep loading and hand-written
// snake_case files stop being silently ignored.
var legacyPascalCaseAliases = map[string]string{
	"DocsDir":                 "docs_dir",
	"CodePaths":               "code_paths",
	"SupportedExtensions":     "supported_extensions",
	"DiscoveryMethod":         "discovery_method",
	"OrphanExcludedTypes":     "orphan_excluded_types",
	"HierarchicalOrphanCheck": "hierarchical_orphan_check",
	"BusinessLayerException":  "business_layer_exception",
	"GitignorePatterns":       "gitignore_patterns",
	"MaxDepth":                "max_depth",
	"DocsDirOverride":         "docs_dir_override",
}

// UnmarshalJSON accepts both the legacy PascalCase keys and the canonical
// snake_case keys for the fields in legacyPascalCaseAliases. If both are
// present for a given field, the snake_case key wins.
func (c *Config) UnmarshalJSON(data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	for pascal, snake := range legacyPascalCaseAliases {
		v, ok := raw[pascal]
		if !ok {
			continue
		}
		if _, hasSnake := raw[snake]; !hasSnake {
			raw[snake] = v
		}
		delete(raw, pascal)
	}

	normalized, err := json.Marshal(raw)
	if err != nil {
		return err
	}

	return json.Unmarshal(normalized, (*configAlias)(c))
}

type LoggingConfig struct {
	LogPath string `json:"log_path"`
}

type LLMProvider struct {
	Name      string `json:"name"`
	BaseURL   string `json:"base_url"`
	TimeoutMs int    `json:"timeout_ms"`
	Type      string `json:"type,omitempty"` // a "passthrough" provider is ignored
}

type ModelConfig struct {
	Tasks    []string `json:"tasks"`
	Priority int      `json:"priority,omitempty"`
}

type LLMConfig struct {
	Providers         []LLMProvider          `json:"providers"`
	Models            map[string]ModelConfig `json:"models"`
	FallbackModel     string                 `json:"fallback_model"`
	HealthTTLs        int                    `json:"health_ttl_ms,omitempty"`
	ModelTTLs         int                    `json:"model_ttl_ms,omitempty"`
	GenerateTimeoutMs int                    `json:"generate_timeout_ms,omitempty"`
	NumCtx            int                    `json:"num_ctx,omitempty"`
}

// DefaultNumCtx is the context window, in tokens, sent with every generate
// call when llm.num_ctx is unset. Ollama's own default (4096) is smaller than
// atd's prompts, which embed a whole atom and a whole source file.
const DefaultNumCtx = 8192

// GetNumCtx returns the context window sent with every generate call,
// falling back to DefaultNumCtx when unset or invalid.
func GetNumCtx() int {
	mu.RLock()
	defer mu.RUnlock()
	if ActiveConfig.LLM.NumCtx <= 0 {
		return DefaultNumCtx
	}
	return ActiveConfig.LLM.NumCtx
}

// DefaultGenerateTimeoutMs bounds a single ollama.Generate/ollama.Embed HTTP
// call when llm.generate_timeout_ms is unset. Distinct from each provider's
// health-check TimeoutMs (used only for the fast /api/tags probe) -- a real
// generate/embed call needs much more headroom than a health check.
const DefaultGenerateTimeoutMs = 120000

// GetGenerateTimeoutMs returns the configured bound for a single
// ollama.Generate/ollama.Embed HTTP call, falling back to
// DefaultGenerateTimeoutMs when unset or invalid.
func GetGenerateTimeoutMs() int {
	mu.RLock()
	defer mu.RUnlock()
	if ActiveConfig.LLM.GenerateTimeoutMs <= 0 {
		return DefaultGenerateTimeoutMs
	}
	return ActiveConfig.LLM.GenerateTimeoutMs
}

type LogEntry struct {
	Time string `json:"time"`
	Tool string `json:"tool"`
	Msg  string `json:"msg"`
}

// FileName is the name of a project's configuration file.
const FileName = ".atd"

// Default returns the settings a project has where its .atd says nothing. The
// maps are new at each call: reading an .atd adds its keys to them.
// @spec-link [[specification_atd_config]]
func Default() Config {
	return Config{
		SupportedExtensions: map[string]bool{
			".go": true, ".py": true, ".ts": true, ".js": true,
			".rs": true, ".java": true, ".c": true, ".cpp": true,
			".h": true, ".hpp": true, ".cs": true, ".php": true,
			".rb": true, ".swift": true, ".kt": true, ".scala": true, ".vue": true,
		},
		LLM: LLMConfig{
			HealthTTLs:        300000, // 5 minutes
			ModelTTLs:         300000, // 5 minutes
			GenerateTimeoutMs: DefaultGenerateTimeoutMs,
		},
		DiscoveryMethod: DiscoveryMethodWalk,
		OrphanExcludedTypes: map[string]bool{
			"MODULE":        true,
			"SPECIFICATION": true,
			"USECASE":       true,
			"USER_STORY":    true,
		},
		HierarchicalOrphanCheck: true,
		BusinessLayerException:  true,
		MaxDepth:                10,
	}
}

// Read returns the settings of one .atd file over the defaults.
// @spec-link [[specification_atd_config]]
func Read(path string) (Config, error) {
	cfg := Default()
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("cannot read the configuration: %w", err)
	}
	err = json.Unmarshal(data, &cfg)
	// A key whose value has the wrong type is passed over, the others are read:
	// projects have such files in use.
	if wrong := (*json.UnmarshalTypeError)(nil); errors.As(err, &wrong) && wrong.Field != "" {
		err = nil
	}
	if err != nil {
		return Config{}, fmt.Errorf("%s is not a valid configuration: %w; correct it, or replace it with 'atd init --force'", path, err)
	}
	return cfg, nil
}

// Anchored returns the settings as those of the project at root. fallback
// tells that nothing marks root as a project: see LoadedFromFallback.
func (c Config) Anchored(root string, fallback bool) Config {
	c.loadedFromDir, c.loadedFromFallback = root, fallback
	return c
}

// LoadFromDir makes the settings of the .atd in dir the active ones, or the
// defaults when dir has none. It looks in no other directory: which project a
// directory belongs to is pkg/workspace's to say.
func LoadFromDir(dir string) error {
	path := filepath.Join(dir, FileName)
	if info, err := os.Stat(path); err != nil || info.IsDir() {
		Restore(Default().Anchored(dir, true))
		return nil
	}
	cfg, err := Read(path)
	if err != nil {
		return err
	}
	Restore(cfg.Anchored(dir, false))
	return nil
}

// Log writes a concise trace to the configured log_path.
func Log(toolName string, message string) {
	mu.RLock()
	logPath := ActiveConfig.Logging.LogPath
	loadedFromDir := ActiveConfig.loadedFromDir
	mu.RUnlock()

	if logPath == "" {
		return
	}

	// Resolve actual log path relative to where .atd was found, if not absolute
	if !filepath.IsAbs(logPath) && loadedFromDir != "" {
		logPath = filepath.Join(loadedFromDir, logPath)
	} else if !filepath.IsAbs(logPath) {
		cwd, _ := os.Getwd()
		logPath = filepath.Join(cwd, logPath)
	}

	err := os.MkdirAll(filepath.Dir(logPath), 0755)
	if err != nil {
		return
	}

	file, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	defer file.Close()

	now := time.Now().UTC().Format(time.RFC3339)
	entry := LogEntry{
		Time: now,
		Tool: toolName,
		Msg:  message,
	}

	data, err := json.Marshal(entry)
	if err == nil {
		file.Write(data)
		file.WriteString("\n")
	}
}

func ProjectRoot() string {
	mu.RLock()
	defer mu.RUnlock()
	return ActiveConfig.loadedFromDir
}

// LoadedFromFallback reports whether nothing marks the active project's root as
// one: it has no .atd and no workspace file lists it. Callers performing
// repo-wide operations (rename propagation, bulk edits) should refuse then.
func LoadedFromFallback() bool {
	mu.RLock()
	defer mu.RUnlock()
	return ActiveConfig.loadedFromFallback
}

// Snapshot returns a copy of the active settings, to be put back with Restore.
// A test that changes the active settings restores them:
//
//	saved := config.Snapshot()
//	t.Cleanup(func() { config.Restore(saved) })
func Snapshot() Config {
	mu.RLock()
	defer mu.RUnlock()
	return ActiveConfig
}

// Restore sets ActiveConfig back to a value previously captured by Snapshot.
func Restore(snap Config) {
	mu.Lock()
	defer mu.Unlock()
	ActiveConfig = snap
}

// IndexDBPath returns the on-disk location of the semantic search index
// database for the given docs directory. The index is stored under the
// user's cache directory (XDG_CACHE_HOME, or ~/.cache as a fallback) rather
// than inside the project's docs/ folder, so building or querying the index
// never drops an artifact into the git working tree. The path is keyed by
// the absolute docs directory so distinct projects (including per-project
// docs dirs in a workspace) get distinct, stable index files.
func IndexDBPath(docsDir string) string {
	key := docsDir
	if abs, err := filepath.Abs(docsDir); err == nil {
		key = abs
	}
	sum := sha256.Sum256([]byte(key))
	hash := hex.EncodeToString(sum[:])[:16]

	cacheRoot := os.Getenv("XDG_CACHE_HOME")
	if cacheRoot == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			home = "."
		}
		cacheRoot = filepath.Join(home, ".cache")
	}
	return filepath.Join(cacheRoot, "atd", hash, "index.db")
}

// DocsDir is the docs path of the active settings.
func DocsDir() string {
	return Snapshot().DocsLocation()
}

// DocsLocation is the docs path, from the root the settings are anchored at.
func (c Config) DocsLocation() string {
	path := "docs"
	for _, set := range []string{c.DocsDirOverride, c.DocsDir, c.DocsPath} {
		if set != "" {
			path = set
			break
		}
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(c.loadedFromDir, path)
	}
	return filepath.Clean(path)
}

// EmbedTask is the task of the models that make embeddings. Vectors of two
// models can't be compared, so no other model stands in for the one it names.
const EmbedTask = "embed"

// ModelForTask returns the active settings' models for a task, by priority.
// Without any it is the fallback model, except for EmbedTask, which has none.
// @spec-link [[service_atd_tiered_provider]]
func ModelForTask(taskType string) []string {
	return Snapshot().ModelsFor(taskType)
}

// ModelsFor is ModelForTask for given settings.
func (c Config) ModelsFor(taskType string) []string {
	var names []string
	for name, mc := range c.LLM.Models {
		if slices.Contains(mc.Tasks, taskType) || (taskType != EmbedTask && slices.Contains(mc.Tasks, "*")) {
			names = append(names, name)
		}
	}
	if len(names) > 0 || taskType == EmbedTask {
		slices.SortFunc(names, func(a, b string) int {
			return cmp.Or(cmp.Compare(c.LLM.Models[b].Priority, c.LLM.Models[a].Priority), cmp.Compare(a, b))
		})
		return names
	}
	return []string{cmp.Or(c.LLM.FallbackModel, c.Model, "llama3.2")}
}
