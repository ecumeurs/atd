---
id: service_atd_tiered_provider
human_name: "ATD Tiered LLM Provider"
type: SERVICE
version: 1.0
status: DRAFT
priority: 5
tags: [atd, llm, provider, tiered]
parents:
  - [[specification_atd_config]]
dependents: []
layer: ARCHITECTURE
---

# ATD Tiered LLM Provider

## INTENT
To resolve which Ollama server and model serve a given task, by checking the configured servers, and to fail plainly when none can.

## THE RULE / LOGIC
`atd config model` shows which servers and models answer.

Given a task type (`code_analysis`, `text_analysis`, `embed`):
1. The candidate models are those of `llm.models` in `.atd` whose tasks name the task or `*`, by priority; with none, the fallback model. `embed` is the exception, because vectors of two models cannot be compared: only a model whose tasks name `embed` serves it, never `*`, `llm.fallback_model`, the old `model` key or the built-in default. With no such model, `index`, `search --query` and the search of `map --file` fail with status 1 before any server is asked, and name the setting to add; loading the `.atd` does not fail for it
2. For each candidate in turn, the first provider of `llm.providers` that has it serves it. A provider is asked for its models on `/api/tags` at its `base_url`, within `timeout_ms`. A `passthrough` provider entry is not a server and is ignored
3. If no candidate is available, `llm.fallback_model` is looked for the same way, except for `embed`
4. If none is found, resolution fails, naming the task, the models it looked for and the servers, and the command that needed the model fails with status 1
5. Once a provider + model is resolved, the actual `Generate`/`Embed` HTTP call is bounded by `llm.generate_timeout_ms` in `.atd` (default 120000ms if unset — separate from the health-check `timeout_ms` used for the `/api/tags` probe in step 2), so a slow or stalled backend fails with a clear "timed out after Nms" error instead of hanging indefinitely. `atd init` and `atd init --upgrade` write this key into the nearest `.atd` at its default value so the bound stays visible rather than an invisible Go-side-only default.
6. Every `Generate` call sends `options.num_ctx` set to `llm.num_ctx` in `.atd` (default 8192 tokens if unset), so the model sees the whole prompt instead of running at Ollama's 4096-token default, which truncates or refuses prompts that embed a whole atom and a whole source file.
7. An embedding that comes back as an empty vector is a failure, which names the model.

## TECHNICAL INTERFACE (The Bridge)
- **Package:** `pkg/ollama` (`provider.go`, `client.go`)
- **Function:** `ResolveProvider(taskType string) → (Resolution, error)`
- **Function:** `Query`/`QueryEmbed` → `Generate`/`Embed(..., timeoutMs int)`
- **Config:** `llm.generate_timeout_ms` (`config.GetGenerateTimeoutMs()`, `config.DefaultGenerateTimeoutMs = 120000`)
- **Config:** `llm.num_ctx` (`config.GetNumCtx()`, `config.DefaultNumCtx = 8192`), sent as `Options.NumCtx` by `Query`
- **Code Tag:** `@spec-link [[service_atd_tiered_provider]]`
