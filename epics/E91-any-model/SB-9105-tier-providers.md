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
| Manual | [`sb-cell(5)`](../../manual/sb-cell.5.md), `sb-models(7)` (new) |
| Laws | LAW-09, LAW-33, LAW-49 (proposed) |
| Depends on | SB-9101, SB-9102, SB-4405, SB-5704, SB-6101 |
| Status | Open |

## Why

The small, deep and vision tiers must share the main model's provider, so a cloud main model with a small model on the machine can't be configured.

## Acceptance criteria

- [ ] Each of small, deep, vision, fallback, embed and rerank may name its own provider, base, key and price, else inherits
- [ ] Each tier is region-checked, priced and gated on its own; the trace names every call's provider
- [ ] The mixed fixture (Ollama cloud main, local small, nomic embeddings, Anthropic deep) reaches each fake

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Per-tier provider config and validation
- [ ] Per-tier clients in wire
- [ ] Trace.Provider
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [34-any-model-local.md](../../docs/34-any-model-local.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
