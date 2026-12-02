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
| Manual | [`sb-cell(5)`](../../manual/sb-cell.5.md), [`sb-models(7)`](../../manual/sb-models.7.md), [`sb-observability(7)`](../../manual/sb-observability.7.md) |
| Laws | LAW-14, LAW-33, LAW-49 (proposed) |
| Depends on | SB-9105, SB-5601, SB-5602, SB-5703 |
| Status | Done |

## Why

The fallback is one model of the same provider, so an outage at that provider stops every answer.

## Acceptance criteria

- [x] `model.fallback` is an ordered list of gated, in-region, under-budget pairs; the single form still reads
- [x] Tried on busy, 5xx, timeout or rate limit, never on a refusal, a policy denial or a failed citation check
- [x] Each switch is traced with its reason and counted on health; with all down, passages only

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Fallback list and gating
- [x] Gateway failover
- [x] Health model.failovers
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [34-any-model-local.md](../../docs/34-any-model-local.md#the-twenty-features).

2026-12-02: built. `wire.FallbackList` (one object or a list, strict); a chain of `gateway.Fallback` over `gateway.Gated` models, each gated (`gatedFor`, the first also by the evals job's `fallback-gated`); the forced probe reaches the first fallback only; `noteFailover` and `Tally.FailOver` put why on the How (`failed_over`); `State.Failovers` counts each hop. Never on a refusal, denial or failed cite (`failover` unchanged). Tested in TestTiersAndFailoverThroughARunningCell (main down, the ungated vLLM fallback skipped, xAI answers with its own key) and TestKeepAnsweringThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
