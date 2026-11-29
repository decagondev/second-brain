---
title: "SB-6906: Early warnings"
summary: "A metric only warns once it's red, when it's too late to act this quarter."
---

# SB-6906: Early warnings

| Field | Value |
|---|---|
| Epic | [E69 Strategy You Can Trace](README.md) |
| Wave / slice | W68 / S68.3 |
| Stories | US-69.3 |
| Manual | [`sb-departments(7)`](../../manual/sb-departments.7.md) |
| Laws | LAW-14 |
| Depends on | SB-6601, SB-6604 |
| Status | Done |

## Why

A metric only warns once it's red, when it's too late to act this quarter.

## Acceptance criteria

- [x] Code projects each metric's pace to its quarter target and its usual range from 13 weeks
- [x] Off pace or out of range warns the owner once, with the method and numbers
- [x] A metric with fewer than 4 weeks of values warns nothing

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Pace and usual range
- [x] The warning
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned.

2026-11-29: built. `paceOf` (least squares over this quarter's values), `usualRange` (10th to 90th percentile), `MetricRow.Pace/OffPace/Usual/OutOfRange`, `ask.WarningsOf` told to the owner once a quarter or period from the business tick (notify kind `goal`, naming no metric or number). Tested in TestPaceAndUsualRange.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
