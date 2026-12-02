---
title: "SB-9107: Check a model before you use it"
summary: "Nothing checks a new provider or model end to end, and only some tiers are gated before they serve."
---

# SB-9107: Check a model before you use it

| Field | Value |
|---|---|
| Epic | [E91 Any Model, One Gateway](README.md) |
| Wave / slice | W90 / S90.2 |
| Stories | US-91.2 |
| Manual | [`sb(1)`](../../manual/sb.1.md), [`sb-models(7)`](../../manual/sb-models.7.md), [`sb-evals(7)`](../../manual/sb-evals.7.md), [`sb-laws(7)`](../../manual/sb-laws.7.md) |
| Laws | LAW-14, LAW-17, LAW-49 (proposed) |
| Depends on | SB-9101, SB-9103, SB-5601 |
| Status | Done |

## Why

Nothing checks a new provider or model end to end, and only some tiers are gated before they serve.

## Acceptance criteria

- [x] `sb model check` reports reachable, key, model, JSON, context, speed, thinking, price, region and data note
- [x] `sb model gate` runs the gate suites and records the result under `state/evals/gates/`
- [x] A route with no current pass falls back to its next gated model, else passages only, with a health notice naming the fix
- [x] LAW-49 (proposed) with a law test over every route and registry provider

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] `sb model check`
- [x] `sb model gate` and the gate records
- [x] Start-up and config-change gating
- [x] LAW-49 `laws/law49.go`
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [34-any-model-local.md](../../docs/34-any-model-local.md#the-twenty-features).

2026-12-02: built. `internal/core/modelgate` (records under `state/evals/gates/`, `CoreSuites`, `Passed`); `gateway.Gated` and `ErrNotGated` on the main and small tiers (`servesGated`; extractive is gated by the release's own evals); health `model.ungated` and `fix`; `sb model check` (`wire.CheckModel`: place, key, presence, answer, JSON, context, thinking, speed, price, gate) and `sb model gate` (the harness through evalcell's new `provider=NAME@BASE#MODEL`, the key in `SB_GATE_MODEL_KEY` only; `--all` for agent and template suites). LAW-49 proposed: `laws/law49.go`, TestLAW49_AModelServesOnlyWhatItPassed, TestSelfUngatedModelsAreCaught. Tested in TestModelCheckAndGate and TestTiersAndFailoverThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
