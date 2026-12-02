---
title: "SB-9105: Each tier its own provider"
summary: "The small, deep and vision tiers must share the main model's provider, so a cloud main model with a small model on the machine can't be configured."
---

# SB-9105: Each tier its own provider

| Field | Value |
|---|---|
| Epic | [E91 Any Model, One Gateway](README.md) |
| Wave / slice | W90 / S90.2 |
| Stories | US-91.2 |
| Manual | [`sb-cell(5)`](../../manual/sb-cell.5.md), [`sb-models(7)`](../../manual/sb-models.7.md) |
| Laws | LAW-09, LAW-33, LAW-49 (proposed) |
| Depends on | SB-9101, SB-9102, SB-4405, SB-5704, SB-6101 |
| Status | Done |

## Why

The small, deep and vision tiers must share the main model's provider, so a cloud main model with a small model on the machine can't be configured.

## Acceptance criteria

- [x] Each of small, deep, vision, fallback, embed and rerank may name its own provider, base, key and price, else inherits
- [x] Each tier is region-checked, priced and gated on its own; the trace names every call's provider
- [x] The mixed fixture (Ollama cloud main, local small, nomic embeddings, Anthropic deep) reaches each fake

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Per-tier provider config and validation
- [x] Per-tier clients in wire
- [x] Trace.Provider
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [34-any-model-local.md](../../docs/34-any-model-local.md#the-twenty-features).

2026-12-02: built. `wire.TierSource` on `model.small`, `model.deep` and `model.vision` (`provider`, `base`, `key`, `region`, `api_version`, `price.stated`); `withSource`, `tierConfig`, `deepConfig`, `checkTiers` (known, priced, keyed, inside `model.region`); each tier's key defaults to its own vault path; health's `model.regions` lists each tier where its own provider runs; `budget.Tally.AddModel` and `Trace.Models`, shown on the How as `models`. Tested in TestParseTierProviders and TestTiersAndFailoverThroughARunningCell. The embedder takes `ollama` or `openaicompat` with no key; a hosted embedder with a key is left out, as the plan's acceptance needed only the local one.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
