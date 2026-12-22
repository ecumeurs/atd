---
id: specification_atd_config
human_name: "ATD Configuration Schema"
type: SPECIFICATION
version: 1.0
status: DRAFT
priority: 5
tags: [atd, config, specification]
parents:
  - [[module_atd_cli]]
dependents:
  - [[service_atd_tiered_provider]]
layer: ARCHITECTURE
---

# ATD Configuration Schema

## INTENT
To define the `.atd` configuration file format that governs all ATD tool behavior — including docs path, LLM providers, model-to-task mappings, bloating thresholds, and logging.

## THE RULE / LOGIC
The `.atd` file is a JSON file, found by walking up from the current directory; its directory is the project root. The old PascalCase keys are read too. It contains:
- `docs_path`: relative path to the ATD docs folder
- `diff_similarity_threshold`: cosine similarity threshold for collision detection (0.0-1.0)
- `bloating_factor`: per-type thresholds for bloat detection
- `logging`: log file path configuration
- `llm.providers`: ordered list of LLM providers (remote → local → ide_agent passthrough)
- `llm.models`: map of model names to their assigned task types
- `llm.fallback_model`: default model when no task-specific model is found

No tool may hardcode an Ollama URL, model name, or path. All must read from this config.

Not built:
- A `.atd` that is not valid JSON stops every command with status 1, naming the file and the error; `init --force` can still replace it. Today it is ignored and the defaults apply.
- Keys that served removed parts (`webui`, `verify`, `bloating_factor`, `diff_similarity_threshold`, a provider of type `passthrough`) are accepted and ignored.
- There is one default list of the types that may be without code.

## TECHNICAL INTERFACE (The Bridge)
- **File:** `.atd` at project root
- **Command:** `atd config list`, `atd config bloating-factor <type>`
- **Loaded by:** `scripts/config/config.go`
- **Code Tag:** `@spec-link [[specification_atd_config]]`
