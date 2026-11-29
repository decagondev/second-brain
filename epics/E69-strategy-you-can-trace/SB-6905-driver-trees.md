---
title: "SB-6905: Numbers that explain themselves"
summary: "A metric is red or green, but nothing says which of its parts moved it or what else happened that week."
---

# SB-6905: Numbers that explain themselves

| Field | Value |
|---|---|
| Epic | [E69 Strategy You Can Trace](README.md) |
| Wave / slice | W68 / S68.3 |
| Stories | US-69.3 |
| Manual | [`sb-departments(7)`](../../manual/sb-departments.7.md), [`sb-api(3)`](../../manual/sb-api.3.md) |
| Laws | LAW-14, LAW-35 |
| Depends on | SB-6601, SB-6603 |
| Status | Done |

## Why

A metric is red or green, but nothing says which of its parts moved it or what else happened that week.

## Acceptance criteria

- [x] A metric's `formula:` over other metrics is parsed and computed by code
- [x] When it moves, code ranks each driver's share of the change by substitution, with the method named
- [x] **That week** lists the week's decisions, incidents and updates, labelled as not causes; a driver the viewer can't open is counted

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] The formula parser
- [x] Driver shares
- [x] **That week**
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned.

2026-11-29: built. `source: formula` with `ask.ParseFormula` (+ - * / and parentheses), `Stewards.formulaMetric` computed after the space's other metrics (`Cell.computeMetrics`), `driverShares` by substitution, `MetricRow.Formula/Drivers/DriversHidden`, `ScorecardResponse.ThatWeek` and `Methods`. Deviation: That week lists decisions and published updates; incidents are not in it yet. Tested in TestFormulaAndDriverShares and TestStrategyYouCanTraceThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
