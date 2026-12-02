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
| Manual | [`sb-cell(5)`](../../manual/sb-cell.5.md), `sb-models(7)` (new) |
| Laws | LAW-07, LAW-33, LAW-49 (proposed) |
| Depends on | SB-9101, SB-5705, SB-1710 |
| Status | Open |

## Why

Ollama works only as a hand-typed OpenAI endpoint, and nothing knows whether a model is pulled or that a `:cloud` model runs off the machine.

## Acceptance criteria

- [ ] `provider: ollama` chats and embeds through `/v1` and probes `/api/tags`, `/api/show` and `/api/version`
- [ ] A remote or `:cloud` model is never local, is priced only by an operator's statement, and is region-checked as `ollama-cloud`
- [ ] `embed.provider: ollama` takes its dimension from `/api/show`; a model not pulled names `ollama pull NAME`

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] A recorded Ollama fake (local, cloud and embedding models)
- [ ] The ollama wire and its probes
- [ ] Embeddings through Ollama
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [34-any-model-local.md](../../docs/34-any-model-local.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
