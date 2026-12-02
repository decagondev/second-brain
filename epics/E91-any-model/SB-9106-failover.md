---
title: "SB-9106: Fail over across providers"
summary: "The fallback is one model of the same provider, so an outage at that provider stops every answer."
---

# SB-9106: Fail over across providers

| Field | Value |
|---|---|
| Epic | [E91 Any Model, One Gateway](README.md) |
| Wave / slice | W90 / S90.2 |
| Stories | US-91.2 |
| Manual | [`sb-cell(5)`](../../manual/sb-cell.5.md), `sb-models(7)` (new), [`sb-observability(7)`](../../manual/sb-observability.7.md) |
| Laws | LAW-14, LAW-33, LAW-49 (proposed) |
| Depends on | SB-9105, SB-5601, SB-5602, SB-5703 |
| Status | Open |

## Why

The fallback is one model of the same provider, so an outage at that provider stops every answer.

## Acceptance criteria

- [ ] `model.fallback` is an ordered list of gated, in-region, under-budget pairs; the single form still reads
- [ ] Tried on busy, 5xx, timeout or rate limit, never on a refusal, a policy denial or a failed citation check
- [ ] Each switch is traced with its reason and counted on health; with all down, passages only

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Fallback list and gating
- [ ] Gateway failover
- [ ] Health model.failovers
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [34-any-model-local.md](../../docs/34-any-model-local.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
