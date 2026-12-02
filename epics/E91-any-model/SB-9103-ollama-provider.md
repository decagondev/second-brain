---
title: "SB-9103: Ollama as a provider"
summary: "Ollama works only as a hand-typed OpenAI endpoint, and nothing knows whether a model is pulled or that a `:cloud` model runs off the machine."
---

# SB-9103: Ollama as a provider

| Field | Value |
|---|---|
| Epic | [E91 Any Model, One Gateway](README.md) |
| Wave / slice | W90 / S90.1 |
| Stories | US-91.1 |
| Manual | [`sb-cell(5)`](../../manual/sb-cell.5.md), [`sb-models(7)`](../../manual/sb-models.7.md) |
| Laws | LAW-07, LAW-33, LAW-49 (proposed) |
| Depends on | SB-9101, SB-5705, SB-1710 |
| Status | Done |

## Why

Ollama works only as a hand-typed OpenAI endpoint, and nothing knows whether a model is pulled or that a `:cloud` model runs off the machine.

## Acceptance criteria

- [x] `provider: ollama` chats and embeds through `/v1` and probes `/api/tags`, `/api/show` and `/api/version`
- [x] A remote or `:cloud` model is never local, is priced only by an operator's statement, and is region-checked as `ollama-cloud`
- [x] `embed.provider: ollama` takes its dimension from `/api/show`; a model not pulled names `ollama pull NAME`

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] A recorded Ollama fake (local, cloud and embedding models)
- [x] The ollama wire and its probes
- [x] Embeddings through Ollama
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [34-any-model-local.md](../../docs/34-any-model-local.md#the-twenty-features).

2026-12-02: built. `internal/adapters/model/ollama` (`Probe.Version/Tags/Show`, `ErrNotPulled` naming `ollama pull NAME`, remote models from `remote_host`), `ollamatest` recorded from Ollama 0.40.17 on the user's machine (glm-5.2:cloud, llama3.1:8b, gemma2:9b, nomic-embed-text); `provider: ollama` and `embed.provider: ollama` (base defaulted, dim from `/api/show`); `providers.CloudModel`; a cloud model is never local, needs a price or `price.stated`, and runs in `ollama-cloud`; `wire.probeOllama` at start. Tested in TestProbe, TestParseRegistryProviders, TestOllamaThroughARunningCell and TestOllamaModelNotPulled.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
