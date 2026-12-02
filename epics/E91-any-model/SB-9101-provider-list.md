---
title: "SB-9101: One list of providers"
summary: "Every provider beyond OpenAI, Anthropic, Groq and OpenRouter is configured by hand, and the cell knows nothing of what each can do."
---

# SB-9101: One list of providers

| Field | Value |
|---|---|
| Epic | [E91 Any Model, One Gateway](README.md) |
| Wave / slice | W90 / S90.1 |
| Stories | US-91.1 |
| Manual | [`sb-cell(5)`](../../manual/sb-cell.5.md), `sb-models(7)` (new) |
| Laws | LAW-07, LAW-09, LAW-33 |
| Depends on | SB-305, SB-5702 |
| Status | Open |

## Why

Every provider beyond OpenAI, Anthropic, Groq and OpenRouter is configured by hand, and the cell knows nothing of what each can do.

## Acceptance criteria

- [ ] A configuration naming each registry provider with only an id and a price validates and calls the documented base
- [ ] Each registry provider passes the model contract test against its recorded fake
- [ ] Every configuration in examples/ and tenants/ validates unchanged; an unknown provider names the registry's list

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] `internal/core/providers` registry
- [ ] Recorded fakes for xAI, Mistral, DeepSeek, Gemini, Together, Fireworks, Cerebras and Azure OpenAI
- [ ] Fold `groq` and `openrouter` into registry entries
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [34-any-model-local.md](../../docs/34-any-model-local.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
