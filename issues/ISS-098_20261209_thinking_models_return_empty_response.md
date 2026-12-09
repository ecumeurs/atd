# Issue: thinking models (qwen3.5, gemma4) return an empty `response`, so atd cannot use them

**ID:** `ISS-098_20261209_thinking_models_return_empty_response`
**Ref:** `ISS-098`
**Date:** 2026-12-09
**Severity:** Medium
**Status:** Open
**Component:** `atd/pkg/ollama/client.go`
**Affects:** every `ollama.Query` caller; model choice in every `.atd` (`llm.models`)
**Seen on:** Ollama 0.40.21, qwen3.5:9b and gemma4:12b, recon prompt with a JSON schema `format`, 2026-12-09
**Reported by:** found while benchmarking models on atd's recon prompt

---

## Summary

atd reads only the `response` field of `/api/generate`. Newer models such as qwen3.5 and gemma4 (the two measured) are thinking models: with Ollama's default settings they put their output in the separate `thinking` field and return an empty `response`. deepseek-r1:7b, which atd uses today, still answered in `response`. Every atd call to such a model therefore fails to parse. This blocks moving atd off its current models (qwen2.5-coder, deepseek-r1:7b, llama3.x), which Ollama now flags as deprecated.

---

## What happens

### Expected

A model configured in `llm.models` answers atd's prompt in `response`, in the requested JSON schema.

### Observed

10 of 10 recon calls (qwen3.5:9b and gemma4:12b, 5 pairs each) returned `response: ""` after generating 39 to 1,406 tokens, all in `thinking`. With `"think": false` added to the request, the same models returned schema-valid JSON on every call that fit the context (see ISS-097 for the ones that did not).

### How to reproduce

1. On Ollama 0.40.x, pull `qwen3.5:9b`.
2. Give it the highest priority for `code_analysis` in `.atd`.
3. `atd map --file <file> --atom <atom>`: the answer fails to parse. (Steps 2 and 3 are guessed; the benchmark sent atd's exact request directly to `/api/generate`.)

---

## Cause

**Confirmed.** `GenerateRequest` has no `think` field and `GenerateResponse` reads only `Response`:

```go
// pkg/ollama/client.go:71 generateHTTP
req := GenerateRequest{Model: model, Prompt: prompt, Stream: false, Format: format, Options: opts}
```

### Where this pattern exists today

All 22 non-test `ollama.Query(...)` call sites go through this one request builder.

---

## Spec and intent

- Specs and decisions: none recorded for LLM request options.
- Intent records: none found for the Ollama client.
- Verdict: **code bug**: atd breaks silently on a class of models it lets users configure.

---

## Risk assessment

| Factor | Value |
|---|---|
| Likelihood | Medium: only once a thinking model is configured, which any model upgrade does |
| Impact | Medium: every LLM command fails to parse; no wrong verdicts, but no verdicts |
| Detectability | Medium: shows as a parse failure, not as the real cause |
| Current mitigation | configs still list only non-thinking models |

---

## Recommended fix

**Short term:** send `"think": false` on every generate request (Ollama 0.40 maps it to the model's lowest reasoning level where it cannot be fully disabled).

**Medium term:** a per-model `think` setting in `llm.models` for tasks where reasoning helps; when it is on, read the answer from `response` and log `thinking` at verbose level only.

**Long term:** when `response` is empty and `thinking` is not, fail with that explanation instead of a JSON parse error.

**Test:** a `client_test` asserting `think` is in the request body; a fake-provider test returning `{"response":"","thinking":"..."}` that expects the explicit error.

---

## Extra data

Benchmark with `"think": false`, recon prompt, 5 arch_gm pairs (3 true, 2 mismatched controls), confidence: qwen3.5:9b 95 / 95 / cut off (ISS-097) / 0 / 85; qwen2.5-coder:14b for reference 95 / 85 / 95 / 0 / 0. qwen3.5:9b is the candidate to replace deepseek-r1:7b (100 / 60 / 65 / 60 / 85) once this and ISS-097 are fixed.

---

## References

- `atd/pkg/ollama/client.go:71` (`generateHTTP`), `:28` (`GenerateResponse`)
- Ollama release notes 0.34.4 (structured outputs on thinking models), 0.40.17 (disabling thinking maps to the lowest level)
- Related: ISS-097 (context window never set)

---

## Change log

- **2026-12-09**: filed.
