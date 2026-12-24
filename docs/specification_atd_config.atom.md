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
To define the `.atd` configuration file format that governs all ATD tool behavior — including docs path, LLM providers, model-to-task mappings, and logging.

## THE RULE / LOGIC
The `.atd` file is a JSON file, found by walking up from the current directory; its directory is the project root. The old PascalCase keys are read too. It contains:
- `docs_path`: relative path to the ATD docs folder
- `logging`: log file path configuration
- `llm.providers`: ordered list of Ollama servers (remote → local)
- `llm.models`: map of model names to their assigned task types; `*` stands for every task except `embed`, which only a model whose tasks name it serves
- `llm.fallback_model`: default model when no task-specific model is found, never used for `embed`

No tool may hardcode an Ollama URL, model name, or path. All must read from this config.

Keys that served removed parts (`webui`, `verify`, `bloating_factor`, `diff_similarity_threshold`, a provider of type `passthrough`) are accepted and ignored.

- A `.atd` that is not valid JSON stops every command of its project with status 1, naming the file and the error; `init --force` can still replace it.
- An `.atd.workspace` that is not valid JSON stops the commands of every project below it with status 1, naming the file and the error.
- Help is printed whatever these files hold: `--help`, `help`, and `config` or `workspace` without a subcommand.
- There is one default list of the types that may be without code.

## TECHNICAL INTERFACE (The Bridge)
- **File:** `.atd` at project root
- **Command:** `atd config list`, `atd config model`
- **Loaded by:** `atd/config/config.go`
- **Code Tag:** `@spec-link [[specification_atd_config]]`
