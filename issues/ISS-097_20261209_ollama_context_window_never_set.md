# Issue: Ollama requests never set `num_ctx`, so prompts past 4,096 tokens are truncated or refused

**ID:** `ISS-097_20261209_ollama_context_window_never_set`
**Ref:** `ISS-097`
**Date:** 2026-12-09
**Severity:** High
**Status:** In Progress
**Component:** `atd/pkg/ollama/provider.go`
**Affects:** every `ollama.Query` caller (22 call sites: `map`/recon, `congruence`, `reconcile`, `audit`, `trace --summary`, `compare`, `fix`, ...); `pkg/ollama/client.go` (`Options`)
**Seen on:** Ollama 0.40.21 (Docker, RTX 3060 12 GB), models qwen2.5-coder:14b, qwen3.5:9b, gemma4:12b; arch_gm atoms and Go files, 2026-12-09
**Reported by:** found while benchmarking models on atd's recon prompt

---

## Summary

atd sends every generation request without a context size, so Ollama runs each model at its default of 4,096 tokens, whatever the model supports (32k for qwen2.5-coder, 256k for qwen3.5 and gemma4). atd's prompts embed a whole atom and a whole source file and reach that limit on ordinary files. Depending on the model, Ollama then either drops the start of the prompt, where atd puts the system objective and the atom, or refuses the request with HTTP 400. The first case is silent: the model judges code against an atom it never saw, and atd reports the verdict as valid.

---

## What happens

### Expected

A recon, congruence or audit prompt reaches the model whole, or atd reports that it does not fit.

### Observed

Recon prompts built exactly as `prompt.ReconBuild` builds them, on five arch_gm (atom, file) pairs: prompt sizes 2,669 to 4,079 tokens, all run at `context_length 4096` (`/api/ps`).

- gemma4:12b: HTTP 400 `the prompt is longer than the context length currently available to the model` on 2 of 5 pairs (`api_replay_command` with `internal/cli/replay.go`, 3.4 KB atom + 8.5 KB file).
- qwen3.5:9b: a 4,059-token prompt left 37 tokens of output; the JSON was cut off (`BADJSON`).
- Older models truncate the prompt from the start instead, with no error.

### How to reproduce

1. Any project whose `.atd` points at Ollama 0.40.x.
2. `atd map --file <a source file of 8 KB or more> --atom <an atom of 3 KB or more>`.
3. On the Ollama host, `curl <host>:11434/api/ps`: `context_length` is 4096; the response's `prompt_eval_count` is at or near 4,096. With gemma4 the call fails with the 400 above. (Step 2 is guessed; the benchmark sent the identical request directly to `/api/generate`.)

---

## Cause

**Confirmed.** `Options.NumCtx` exists but nothing sets it; `Query` passes `nil` options:

```go
// pkg/ollama/client.go:22
type Options struct {
    Temperature float64 `json:"temperature,omitempty"`
    NumCtx      int     `json:"num_ctx,omitempty"`
}
// pkg/ollama/provider.go:208 (Query), the only Generate call outside tests
return Generate(res.BaseURL, res.Model, prompt, format, nil, config.GetGenerateTimeoutMs())
```

### Where this pattern exists today

All 22 non-test `ollama.Query(...)` call sites. Embeddings (`Embed`) are not affected at the sizes atd chunks to.

---

## Spec and intent

- Specs and decisions: none recorded for LLM request options.
- Intent records: none found for the Ollama client.
- Verdict: **code bug**. A truncated prompt makes every LLM verdict atd reports unreliable, with no sign of it.

---

## Risk assessment

| Factor | Value |
|---|---|
| Likelihood | High: any file over ~8 KB with a mid-sized atom |
| Impact | High: wrong compliance and congruence verdicts, presented as valid |
| Detectability | Low for truncating models (silent); Medium for refusing ones (HTTP 400) |
| Current mitigation | none |

---

## Recommended fix

**Short term:** add `llm.num_ctx` to `.atd` (default 8192) and pass it as `Options{NumCtx: ...}` from `Query`. 8,192 fits qwen2.5-coder:14b on a 12 GB GPU (9.5 GB at 4k, about +1.6 GB of KV cache at 8k).

**Medium term:** let a model entry in `llm.models` override `num_ctx`; before sending, compare an estimate of the prompt's tokens with `num_ctx` and fail loudly ("prompt too large for model X") instead of letting Ollama truncate.

**Long term:** check `prompt_eval_count` in the response against the estimate, and treat a mismatch as a failed call.

**Test:** a `client_test` asserting `num_ctx` is present in the request body built by `Query`; a live test (`live_llm_test.go`) that runs recon on a fixture pair larger than 4,096 tokens and expects a full JSON answer.

---

## Extra data

Benchmark (recon prompt, 5 arch_gm pairs, thinking off where relevant): prompt tokens 2,669 / 2,712 / 3,047 / 3,480 / 4,079 for qwen2.5-coder:14b. Native context lengths from `/api/show`: qwen2.5-coder:14b 32,768; qwen3.5:9b and gemma4:12b 262,144.

---

## References

- `atd/pkg/ollama/client.go:22` (`Options`), `:71` (`generateHTTP`)
- `atd/pkg/ollama/provider.go:200` (`Query`)
- `atd/pkg/prompt/recon.go` (`ReconBuild`)
- Related: ISS-098 (thinking models return an empty `response`)

---

## Change log

- **2026-12-09**: filed.
- **2026-12-09**: short-term fix committed in `f46b93f` (merged `c5b6ea1`): `llm.num_ctx` (`config.GetNumCtx`, default 8192) sent as `Options.NumCtx` by `Query`; covered by `pkg/ollama/provider_numctx_test.go`; `service_atd_tiered_provider` step 6 added. Live check on arch_gm: `atd map --file internal/cli/replay.go --atom api_replay_command` returned full JSON, qwen2.5-coder:14b loaded at context 8192, 10.3 GB, fully on GPU. Open: `atd init`/`--upgrade` do not yet write `num_ctx` into `.atd`; the medium-term size check.
