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
| Manual | [`sb(1)`](../../manual/sb.1.md), `sb-models(7)` (new), [`sb-evals(7)`](../../manual/sb-evals.7.md), [`sb-laws(7)`](../../manual/sb-laws.7.md) |
| Laws | LAW-14, LAW-17, LAW-49 (proposed) |
| Depends on | SB-9101, SB-9103, SB-5601 |
| Status | Open |

## Why

Nothing checks a new provider or model end to end, and only some tiers are gated before they serve.

## Acceptance criteria

- [ ] `sb model check` reports reachable, key, model, JSON, context, speed, thinking, price, region and data note
- [ ] `sb model gate` runs the gate suites and records the result under `state/evals/gates/`
- [ ] A route with no current pass falls back to its next gated model, else passages only, with a health notice naming the fix
- [ ] LAW-49 (proposed) with a law test over every route and registry provider

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] `sb model check`
- [ ] `sb model gate` and the gate records
- [ ] Start-up and config-change gating
- [ ] LAW-49 `laws/law49.go`
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [34-any-model-local.md](../../docs/34-any-model-local.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
