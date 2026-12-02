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
| Manual | [`sb-cell(5)`](../../manual/sb-cell.5.md), [`sb-models(7)`](../../manual/sb-models.7.md) |
| Laws | LAW-07, LAW-09, LAW-33 |
| Depends on | SB-305, SB-5702 |
| Status | Done |

## Why

Every provider beyond OpenAI, Anthropic, Groq and OpenRouter is configured by hand, and the cell knows nothing of what each can do.

## Acceptance criteria

- [x] A configuration naming each registry provider with only an id and a price validates and calls the documented base
- [x] Each registry provider passes the model contract test against its recorded fake
- [x] Every configuration in examples/ and tenants/ validates unchanged; an unknown provider names the registry's list

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] `internal/core/providers` registry
- [x] Recorded fakes for xAI, Mistral, DeepSeek, Gemini, Together, Fireworks, Cerebras and Azure OpenAI
- [x] Fold `groq` and `openrouter` into registry entries
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [34-any-model-local.md](../../docs/34-any-model-local.md#the-twenty-features).

2026-12-02: built. `internal/core/providers`: sixteen providers and `openaicompat` (wire, default base, key variable, auth header, api-version, place, capabilities, thinking-off fields, data note), `providers.OnMachine`; `openaicompat.Client.AuthHeader/Query/ThinkingOff`; sb-cell(5) `model.provider` from the registry with `base` defaulted (`Config.applyRegistry`), `model.api_version`, `model.batch` for a provider with the Batch API; wire builds every OpenAI-format provider from its entry. ADR-0028. Tested in TestRegistryProvidersPassTheContract (every entry against the recorded fake), TestAuthHeaderAndQuery and TestParseRegistryProviders. `groq` and `openrouter` keep their packages for the contract test; the cell builds them from the registry.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
