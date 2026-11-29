---
title: "SB-6907: The yearly plan"
summary: "The quarter has a planning draft, the year has none."
---

# SB-6907: The yearly plan

| Field | Value |
|---|---|
| Epic | [E69 Strategy You Can Trace](README.md) |
| Wave / slice | W68 / S68.3 |
| Stories | US-69.2 |
| Manual | [`sb-space(5)`](../../manual/sb-space.5.md), [`sb-departments(7)`](../../manual/sb-departments.7.md) |
| Laws | LAW-14, LAW-29 |
| Depends on | SB-6903, SB-6805, SB-4805 |
| Status | Done |

## Why

The quarter has a planning draft, the year has none.

## Acceptance criteria

- [x] sb-space(5) `yearly_plan: MONTH-DAY` drafts next year's plan on that day for the stewards
- [x] Every section is cited or counted
- [x] The current plan stays until the new one is published

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] The setting
- [x] The draft
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned.

2026-11-29: built. sb-space(5) `yearly_plan: MM-DD` (`Space.YearlyPlan`), `Stewards.DraftYearlyPlan` by code (kind `yearly-plan`), `Cell.strategy` in the business tick once a year (`businessState.Yearly`), `ask.PlanDay`. Tested in TestStrategyYouCanTraceThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
