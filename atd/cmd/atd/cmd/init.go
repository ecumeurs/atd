package cmd

// @spec-link [[service_atd_init]]

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"atd-tools/config"
	"atd-tools/pkg/workspace"
	"github.com/spf13/cobra"
)

// hookHeader is the second line of every pre-commit hook atd has written.
const hookHeader = "# ATD Structural Integrity Check"

const preCommitHookContent = `#!/bin/bash
` + hookHeader + `
# Zero-latency, LLM-free structural bouncer.
# Ensures every ARCHITECTURE or IMPLEMENTATION atom staged for commit
# declares at least one parent, preventing orphaned lower-layer atoms.
#
# Installed automatically by: atd init / atd init --upgrade

# Link tags: refuse a commit whose staged lines add a @spec-link/@test-link
# that names no atom, is attached to no declaration (file-wide), or links a
# REQUIREMENT / USER_STORY / VISION / CONTRACT atom outside an end-to-end
# test. Tags already in the files are left alone. Skipped when the atd on
# PATH predates this check.
if command -v atd >/dev/null 2>&1 && atd links --help 2>/dev/null | grep -q -- '--staged'; then
  if ! atd links --staged; then
    echo "🛑 ATD link check failed. Commit aborted."
    exit 1
  fi
fi

STAGED_ATOMS=$(git diff --cached --name-only --diff-filter=ACM | grep '\.atom\.md$')

if [ -z "$STAGED_ATOMS" ]; then
  exit 0
fi

FAIL=0

echo "🔍 Running ATD Structural Integrity Check..."

# Does HEAD exist yet? (false on a brand-new repo's very first commit)
HEAD_EXISTS=1
if ! git rev-parse --verify HEAD >/dev/null 2>&1; then
  HEAD_EXISTS=0
fi

for file in $STAGED_ATOMS; do
  LAYER=$(grep -E "^layer:" "$file" | awk '{print $2}' | tr -d '\r')
  PARENTS_COUNT=$(awk '/^parents:/ {flag=1; next} /^[^ -]/ {flag=0} flag && /-[[:space:]]+\[\[.*\]\]/ {print}' "$file" | wc -l)

  if [[ "$LAYER" == "IMPLEMENTATION" || "$LAYER" == "ARCHITECTURE" ]]; then
    if [ "$PARENTS_COUNT" -eq 0 ]; then
      # Only block the commit if THIS commit introduces or worsens the orphan
      # condition. A pre-existing orphan (already zero parents at HEAD, and
      # not newly added by this commit) is not this commit's problem -- warn
      # but don't fail, so debt stays visible without ambushing whoever next
      # happens to touch the file for an unrelated reason.
      IS_NEW=1
      if [ "$HEAD_EXISTS" -eq 1 ] && git cat-file -e "HEAD:$file" 2>/dev/null; then
        IS_NEW=0
      fi

      if [ "$IS_NEW" -eq 1 ]; then
        echo "❌ ERROR: Orphaned Atom Detected -> $file"
        echo "   Reason: This is a newly added $LAYER atom but has no parents defined."
        echo "   Fix 1 : Add a parent business/design requirement -> parents: [[req_your_parent]]"
        echo "   Fix 2 : Use the escape hatch -> parents: [[req_tech_debt_backlog]]"
        echo ""
        FAIL=1
      else
        HEAD_PARENTS_COUNT=$(git show "HEAD:$file" 2>/dev/null | awk '/^parents:/ {flag=1; next} /^[^ -]/ {flag=0} flag && /-[[:space:]]+\[\[.*\]\]/ {print}' | wc -l)
        if [ "$HEAD_PARENTS_COUNT" -eq 0 ]; then
          echo "⚠️  pre-existing orphan, not blocking: $file"
        else
          echo "❌ ERROR: Orphaned Atom Detected -> $file"
          echo "   Reason: This is an $LAYER atom whose last parent was just removed."
          echo "   Fix 1 : Add a parent business/design requirement -> parents: [[req_your_parent]]"
          echo "   Fix 2 : Use the escape hatch -> parents: [[req_tech_debt_backlog]]"
          echo ""
          FAIL=1
        fi
      fi
    fi
  fi
done

if [ "$FAIL" -eq 1 ]; then
  echo "🛑 ATD Check Failed. Commit aborted. Please fix the above atoms."
  exit 1
fi

# Dogfood gate (test_atd_07_26.md §3.4, WP-3): if this checkout carries the
# ATD toolkit's own Makefile with a dogfood-quick target, run the fast
# lint-ratchet subset whenever an atom is staged. This is a no-op (skipped
# silently) in any downstream project that only installed this hook via
# 'atd init'/'atd init --upgrade' and doesn't have atd/Makefile at all -- the
# hook stays generic; only ATD's own repo dogfoods itself here. Kept fast on
# purpose: it is pure file parsing plus link resolution against the already
# staged docs corpus, no binary build and no full 'check --full' walk (that
# full gate is 'make -C atd dogfood', a manual/CI step).
if [ -f "atd/Makefile" ] && grep -q '^dogfood-quick:' atd/Makefile; then
  echo "🔍 Running ATD dogfood gate (quick)..."
  if ! make -C atd dogfood-quick; then
    echo "🛑 Dogfood gate failed (new lint finding vs. atd/testdata/dogfood_baseline.txt)."
    echo "   Run 'make -C atd dogfood' for the full report, fix the atom, or if it is"
    echo "   genuinely pre-existing/accepted debt: 'make -C atd dogfood-update-baseline'."
    exit 1
  fi
fi

echo "✅ ATD Check Passed."
exit 0
`

const techDebtAtomContent = `---
id: req_tech_debt_backlog
human_name: Technical Debt Backlog
type: REQUIREMENT
layer: BUSINESS
version: 1.0
status: STABLE
priority: 3
tags: [tech-debt, escape-hatch, governance]
parents: []
dependents: []
---
# Technical Debt Backlog

## INTENT
Acts as a temporary anchor for implementation atoms created without formal business requirements.

## THE RULE / LOGIC
Any ARCHITECTURE or IMPLEMENTATION atom that cannot yet be traced to a real business requirement must declare ` + "`[[req_tech_debt_backlog]]`" + ` as its parent rather than being committed without traceability. These atoms must be groomed and re-parented to proper business atoms during scheduled tech-debt cycles.

- **This is not a free pass.** Using this anchor must be intentional and visible to reviewers.
- **Cycle responsibility:** The team must periodically list the atoms whose parent is this one and groom them toward real requirements.
- **Acceptable scenarios:** rapid prototyping, emergency fixes, infrastructure atoms with no direct user story.

## TECHNICAL INTERFACE (The Bridge)
- **Code Tag:** ` + "`@spec-link [[req_tech_debt_backlog]]`" + ` — do not use in source code; this is documentation-only.
- **Query:** ` + "`atd weave`" + `, then ` + "`atd trace req_tech_debt_backlog`" + ` lists the tech debt atoms among its dependents.

## EXPECTATION (For Testing)
- No atom at ARCHITECTURE or IMPLEMENTATION layer is committed with an empty ` + "`parents`" + ` list.
- The count of atoms pointing here decreases over time, not increases.
`

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Bootstrap a .atd config file in a directory",
	Long: `Create a default .atd configuration file in the specified directory.

atd init must be run once per project before any other atd command.
It writes a complete default configuration including docs path, LLM provider
chain, and model assignments, and installs the ATD pre-commit hook. A
pre-commit hook atd did not write is kept in a file beside it.

Use --upgrade on an existing project to install or refresh the pre-commit hook
and ensure the tech-debt escape-hatch atom exists without touching .atd.

Examples:
  atd init                       # Initialize in current directory
  atd init --dir /path/to/proj   # Initialize in a specific directory
  atd init --docs specs/ --model deepseek-r1:7b
  atd init --force               # Overwrite an existing .atd
  atd init --upgrade             # Install hook + atom only (safe on existing projects)`,
	RunE: func(cmd *cobra.Command, args []string) error {
		dir, _ := cmd.Flags().GetString("dir")
		docsPath, _ := cmd.Flags().GetString("docs")
		model, _ := cmd.Flags().GetString("model")
		force, _ := cmd.Flags().GetBool("force")
		upgrade, _ := cmd.Flags().GetBool("upgrade")

		result, err := runInit(dir, docsPath, model, force, upgrade)
		if err != nil {
			return err
		}
		fmt.Println(result)
		return nil
	},
}

// replacesConfig reports whether a command writes a new .atd whatever the one
// in place holds.
func replacesConfig(cmd *cobra.Command) bool {
	if cmd != initCmd {
		return false
	}
	force, _ := cmd.Flags().GetBool("force")
	upgrade, _ := cmd.Flags().GetBool("upgrade")
	return force && !upgrade
}

// runInit creates a .atd file in dir with the provided defaults, installs the
// pre-commit hook, and ensures the tech-debt escape-hatch atom exists.
// When upgrade is true, the .atd file is left untouched.
func runInit(dir, docsPath, model string, force, upgrade bool) (string, error) {
	if dir == "" {
		var err error
		dir, err = os.Getwd()
		if err != nil {
			return "", fmt.Errorf("cannot determine current directory: %w", err)
		}
	}

	absDir, err := filepath.Abs(dir)
	if err != nil {
		return "", fmt.Errorf("invalid directory: %w", err)
	}

	if stat, err := os.Stat(absDir); err != nil || !stat.IsDir() {
		return "", fmt.Errorf("directory does not exist: %s", absDir)
	}

	if docsPath == "" {
		docsPath = "docs/"
	}
	if model == "" {
		model = "llama3.2"
	}

	var msgs []string

	if upgrade {
		// In upgrade mode, read existing .atd to discover the real docs path.
		project, err := workspace.Open(absDir)
		if err != nil {
			return "", err
		}
		if project.Settings.DocsPath != "" {
			docsPath = project.Settings.DocsPath
		}

		atdPath := filepath.Join(project.Root, config.FileName)
		_, statErr := os.Stat(atdPath)
		switch {
		case statErr != nil:
			// The project has no .atd: nothing to backfill.
			msgs = append(msgs, "Mode:    upgrade (no .atd found — config unchanged)")
		default:
			changed, backfillErr := backfillGenerateTimeoutMs(atdPath)
			switch {
			case backfillErr != nil:
				msgs = append(msgs, fmt.Sprintf("Config:  SKIPPED backfilling llm.generate_timeout_ms (%s)", backfillErr))
			case changed:
				msgs = append(msgs, fmt.Sprintf("Config:  added default llm.generate_timeout_ms=%d to %s", config.DefaultGenerateTimeoutMs, atdPath))
			default:
				msgs = append(msgs, "Mode:    upgrade (config unchanged)")
			}
		}
	} else {
		atdPath := filepath.Join(absDir, ".atd")

		if _, err := os.Stat(atdPath); err == nil && !force {
			return "", fmt.Errorf(".atd already exists at %s — use --force to overwrite, or --upgrade to add governance files only", atdPath)
		}

		cfg := config.Config{
			DocsPath: docsPath,
			Model:    model,
			Logging: config.LoggingConfig{
				LogPath: ".agent/logs/atd_trace.log",
			},
			LLM: config.LLMConfig{
				Providers: []config.LLMProvider{
					{Name: "remote", BaseURL: "http://192.168.1.10:11434", TimeoutMs: 2000},
					{Name: "local", BaseURL: "http://localhost:11434", TimeoutMs: 500},
				},
				Models: map[string]config.ModelConfig{
					"qwen2.5-coder:14b": {Tasks: []string{"code_analysis"}, Priority: 50},
					"deepseek-r1:7b":    {Tasks: []string{"code_analysis", "text_analysis"}, Priority: 40},
					"llama3.1:8b":       {Tasks: []string{"*"}, Priority: 20},
					"llama3.2":          {Tasks: []string{"*"}, Priority: 10},
					"nomic-embed-text":  {Tasks: []string{"embed"}, Priority: 100},
				},
				FallbackModel:     model,
				GenerateTimeoutMs: config.DefaultGenerateTimeoutMs,
			},
		}

		data, err := json.MarshalIndent(cfg, "", "  ")
		if err != nil {
			return "", fmt.Errorf("failed to marshal config: %w", err)
		}

		if err := os.WriteFile(atdPath, data, 0644); err != nil {
			return "", fmt.Errorf("failed to write .atd: %w", err)
		}
		msgs = append(msgs, fmt.Sprintf("Config:  %s", atdPath))

		// Create docs directory if it doesn't exist.
		docsAbs := filepath.Join(absDir, docsPath)
		if _, err := os.Stat(docsAbs); os.IsNotExist(err) {
			if mkErr := os.MkdirAll(docsAbs, 0755); mkErr != nil {
				return "", fmt.Errorf("created .atd but failed to create docs dir %s: %w", docsAbs, mkErr)
			}
			msgs = append(msgs, fmt.Sprintf("Docs:    %s (created)", docsAbs))
		} else {
			msgs = append(msgs, fmt.Sprintf("Docs:    %s", docsAbs))
		}
	}

	// Install pre-commit hook.
	hookPath, savedPath, hookErr := installPreCommitHook(absDir)
	if hookErr != nil {
		msgs = append(msgs, fmt.Sprintf("Hook:    SKIPPED (%s)", hookErr))
	} else {
		msgs = append(msgs, fmt.Sprintf("Hook:    %s", hookPath))
		if savedPath != "" {
			msgs = append(msgs, fmt.Sprintf("Saved:   %s (the hook that was there; it no longer runs)", savedPath))
		}
	}

	// Ensure tech-debt escape-hatch atom.
	docsAbs := filepath.Join(absDir, docsPath)
	atomPath, atomCreated, atomErr := ensureTechDebtAtom(docsAbs)
	if atomErr != nil {
		msgs = append(msgs, fmt.Sprintf("Atom:    SKIPPED (%s)", atomErr))
	} else if atomCreated {
		msgs = append(msgs, fmt.Sprintf("Atom:    %s (created)", atomPath))
	} else {
		msgs = append(msgs, fmt.Sprintf("Atom:    %s (already exists)", atomPath))
	}

	return "Initialized ATD project.\n  " + strings.Join(msgs, "\n  "), nil
}

// installPreCommitHook writes the ATD structural check hook to
// .git/hooks/pre-commit. It returns the hook's path and, when a hook atd did
// not write was there, the path it is now kept at. It fails when the directory
// is not a git repo.
// @spec-link [[service_atd_init]]
func installPreCommitHook(projectDir string) (hookPath, savedPath string, err error) {
	gitHooksDir := filepath.Join(projectDir, ".git", "hooks")
	if _, err := os.Stat(gitHooksDir); os.IsNotExist(err) {
		return "", "", fmt.Errorf("no .git/hooks/ found — not a git repository")
	}
	hookPath = filepath.Join(gitHooksDir, "pre-commit")
	if savedPath, err = setAsideForeignHook(hookPath); err != nil {
		return "", "", err
	}
	if err := writeHook(hookPath); err != nil {
		if savedPath != "" {
			err = errors.Join(err, os.Rename(savedPath, hookPath))
		}
		return "", "", fmt.Errorf("failed to write hook: %w", err)
	}
	return hookPath, savedPath, nil
}

// writeHook writes atd's hook and leaves it executable. An existing file keeps
// its mode when written to, so the mode is set first: it may be read-only too.
func writeHook(path string) error {
	if info, err := os.Stat(path); err == nil {
		if err := os.Chmod(path, info.Mode().Perm()|0755); err != nil {
			return err
		}
	}
	return os.WriteFile(path, []byte(preCommitHookContent), 0755)
}

// setAsideForeignHook moves a hook atd did not write to a free name beside it
// and returns that name, or "" when there was nothing to keep. Moving, not
// copying, leaves what a linked hook points to untouched.
// @spec-link [[service_atd_init]]
func setAsideForeignHook(hookPath string) (string, error) {
	if _, err := os.Lstat(hookPath); os.IsNotExist(err) {
		return "", nil
	}
	content, err := os.ReadFile(hookPath)
	switch {
	case err == nil && isATDHook(content):
		return "", nil
	// A link to nothing, or a file that can't be read, can't be known to be
	// atd's: it is kept too.
	case err != nil && !os.IsNotExist(err) && !os.IsPermission(err):
		return "", fmt.Errorf("cannot read the hook already there: %w", err)
	}

	saved := hookPath + ".saved"
	for n := 1; ; n++ {
		if _, err := os.Lstat(saved); os.IsNotExist(err) {
			break
		} else if err != nil {
			return "", fmt.Errorf("cannot keep the hook already there: %w", err)
		}
		saved = fmt.Sprintf("%s.saved.%d", hookPath, n)
	}
	if err := os.Rename(hookPath, saved); err != nil {
		return "", fmt.Errorf("cannot keep the hook already there: %w", err)
	}
	return saved, nil
}

func isATDHook(content []byte) bool {
	lines := strings.SplitN(string(content), "\n", 3)
	return len(lines) > 1 && strings.TrimRight(lines[1], "\r") == hookHeader
}

// ensureTechDebtAtom creates docs/req_tech_debt_backlog.atom.md if it does not
// already exist. Returns (path, created, error).
func ensureTechDebtAtom(docsDir string) (string, bool, error) {
	atomPath := filepath.Join(docsDir, "req_tech_debt_backlog.atom.md")
	if _, err := os.Stat(atomPath); err == nil {
		return atomPath, false, nil
	}
	if err := os.MkdirAll(docsDir, 0755); err != nil {
		return "", false, fmt.Errorf("failed to create docs dir: %w", err)
	}
	if err := os.WriteFile(atomPath, []byte(techDebtAtomContent), 0644); err != nil {
		return "", false, fmt.Errorf("failed to write atom: %w", err)
	}
	return atomPath, true, nil
}

// backfillGenerateTimeoutMs adds llm.generate_timeout_ms to an existing .atd
// file at its default value, if (and only if) the file already has an "llm"
// block that is missing the key. It never fabricates an "llm" block for a
// project that has none, and no-ops when the key is already present — the
// new field must be visible in .atd at its default value (not just an
// invisible Go-side default) for `atd init --upgrade` on pre-existing
// projects, mirroring the fresh-init path which writes it explicitly.
//
// Rewriting via a generic map necessarily alphabetizes .atd's top-level
// keys on this one-time backfill; deemed an acceptable, clearly-messaged
// tradeoff over depending on a JSON-patch library.
func backfillGenerateTimeoutMs(atdPath string) (bool, error) {
	data, err := os.ReadFile(atdPath)
	if err != nil {
		return false, fmt.Errorf("failed to read %s: %w", atdPath, err)
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return false, fmt.Errorf("failed to parse %s: %w", atdPath, err)
	}

	llmRaw, ok := raw["llm"]
	if !ok {
		return false, nil
	}

	var llm map[string]json.RawMessage
	if err := json.Unmarshal(llmRaw, &llm); err != nil {
		return false, fmt.Errorf("failed to parse llm block in %s: %w", atdPath, err)
	}

	if _, exists := llm["generate_timeout_ms"]; exists {
		return false, nil
	}

	llm["generate_timeout_ms"] = json.RawMessage(fmt.Sprintf("%d", config.DefaultGenerateTimeoutMs))
	newLLMRaw, err := json.Marshal(llm)
	if err != nil {
		return false, fmt.Errorf("failed to re-marshal llm block: %w", err)
	}
	raw["llm"] = newLLMRaw

	out, err := json.MarshalIndent(raw, "", "  ")
	if err != nil {
		return false, fmt.Errorf("failed to re-marshal %s: %w", atdPath, err)
	}
	if err := os.WriteFile(atdPath, out, 0644); err != nil {
		return false, fmt.Errorf("failed to write %s: %w", atdPath, err)
	}
	return true, nil
}

func init() {
	rootCmd.AddCommand(initCmd)
	initCmd.Flags().String("dir", "", "Target directory (defaults to current directory)")
	initCmd.Flags().String("docs", "docs/", "Path to docs folder (relative to target dir)")
	initCmd.Flags().String("model", "llama3.2", "Default fallback model name")
	initCmd.Flags().Bool("force", false, "Overwrite an existing .atd file")
	initCmd.Flags().Bool("upgrade", false, "Install hook and atom only — safe to run on existing projects")
}
