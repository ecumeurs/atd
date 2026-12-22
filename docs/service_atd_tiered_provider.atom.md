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
To automatically resolve which LLM provider and model to use for any given task type, by checking providers in priority order and falling back gracefully to IDE Agent passthrough when no Ollama instance is available.

## THE RULE / LOGIC
(Not built: there is no passthrough hand-over to an IDE agent. When no model answers, the command that needed one fails with status 1, names the missing model and writes nothing; a `passthrough` provider entry is accepted and ignored.)

`atd config model` shows which servers and models answer.

Given a task type (e.g. `audit_code`, `audit_bloat`, `embed`):
1. Look up which model handles this task from `llm.models` in `.atd`
2. For each provider in `llm.providers` order:
   - If type is `passthrough` → return IDE Agent fallback
   - Call `/api/tags` on the provider's `base_url` with `timeout_ms`
   - If desired model is available → return this provider + model
   - If desired model is not found but `fallback_model` is → return provider + fallback
3. If no provider reachable → return IDE Agent fallback
4. Exception: `embed` task has NO IDE fallback — returns error if Nomic is unavailable
5. Once a provider + model is resolved, the actual `Generate`/`Embed` HTTP call is bounded by `llm.generate_timeout_ms` in `.atd` (default 120000ms if unset — separate from the health-check `timeout_ms` used for the `/api/tags` probe in step 2), so a slow or stalled backend fails with a clear "timed out after Nms" error instead of hanging indefinitely. `atd init` and `atd init --upgrade` write this key into the nearest `.atd` at its default value so the bound stays visible rather than an invisible Go-side-only default.
6. Every `Generate` call sends `options.num_ctx` set to `llm.num_ctx` in `.atd` (default 8192 tokens if unset), so the model sees the whole prompt instead of running at Ollama's 4096-token default, which truncates or refuses prompts that embed a whole atom and a whole source file.

## TECHNICAL INTERFACE (The Bridge)
- **Package:** `pkg/ollama` (`provider.go`, `client.go`)
- **Function:** `ResolveProvider(taskType string) → Resolution`
- **Function:** `Query`/`QueryEmbed` → `Generate`/`Embed(..., timeoutMs int)`
- **Config:** `llm.generate_timeout_ms` (`config.GetGenerateTimeoutMs()`, `config.DefaultGenerateTimeoutMs = 120000`)
- **Config:** `llm.num_ctx` (`config.GetNumCtx()`, `config.DefaultNumCtx = 8192`), sent as `Options.NumCtx` by `Query`
- **Code Tag:** `@spec-link [[service_atd_tiered_provider]]`
