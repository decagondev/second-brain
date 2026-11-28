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
| Status | Done |

## Why

Goals have no numbers: nothing names a weekly measure with an owner and a target.

## Acceptance criteria

- [x] A document with `type: metric` front matter (owner, unit, target, direction, cadence, source) becomes a metric, parsed like a goal
- [x] A metric with a missing or bad field is listed for its owner with the reason and never shown with a guessed value
- [x] An answer about a metric quotes its latest computed value and the week it's for, never one the model wrote

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] `ask.ParseMetric`
- [x] Metric listing and its reasons
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: planned.

2026-11-28: built. `ask.ParseMetric` reads `type: metric` front matter (owner, target, unit, direction, cadence, source) with a reason for every missing or bad key; a metric with a problem is never shown with a value and is listed for its owner under the scorecard's `problems`. An answer citing a metric gets its newest value as a passage (`metricPassages`), and `tableCheck` drops a claim on a metric that states a number neither passage holds. Tested in TestParseMetric, TestMetricPassage and TestRunTheWeekThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
