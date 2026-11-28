---
title: "SB-6601: Metrics"
summary: "Goals have no numbers: nothing names a weekly measure with an owner and a target."
---

# SB-6601: Metrics

| Field | Value |
|---|---|
| Epic | [E66 Run the Week](README.md) |
| Wave / slice | W65 / S65.1 |
| Stories | US-66.1 |
| Manual | [`sb-space(5)`](../../manual/sb-space.5.md), [`sb-departments(7)`](../../manual/sb-departments.7.md) |
| Laws | LAW-01, LAW-14 |
| Depends on | SB-4101, SB-4307 |
| Status | Open |

## Why

Goals have no numbers: nothing names a weekly measure with an owner and a target.

## Acceptance criteria

- [ ] A document with `type: metric` front matter (owner, unit, target, direction, cadence, source) becomes a metric, parsed like a goal
- [ ] A metric with a missing or bad field is listed for its owner with the reason and never shown with a guessed value
- [ ] An answer about a metric quotes its latest computed value and the week it's for, never one the model wrote

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] `ask.ParseMetric`
- [ ] Metric listing and its reasons
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: planned.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
