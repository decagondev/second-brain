---
title: "SB-6904: Every goal traces up"
summary: "A goal that supports nothing in the plan goes unnoticed."
---

# SB-6904: Every goal traces up

| Field | Value |
|---|---|
| Epic | [E69 Strategy You Can Trace](README.md) |
| Wave / slice | W68 / S68.2 |
| Stories | US-69.2 |
| Manual | [`sb-departments(7)`](../../manual/sb-departments.7.md), [`sb-api(3)`](../../manual/sb-api.3.md) |
| Laws | LAW-24, LAW-35 |
| Depends on | SB-6903 |
| Status | Done |

## Why

A goal that supports nothing in the plan goes unnoticed.

## Acceptance criteria

- [x] Goals, metrics and projects name the target they `support:`
- [x] The plan shows each target with what supports it, and a viewer who can't open a goal sees it counted
- [x] Targets with nothing under them and goals that support nothing are on the steward's review list

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] `supports:` front matter
- [x] The plan's tree
- [x] The review list section
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned.

2026-11-29: built. `supports:` on goals and metrics and `Project.Supports` (`ProjectInput.Supports`, `Stewards.ProjectsIn`); `PlanItem.Under`, `Nothing`, `PlanResponse.Hidden` and `Unlinked` for stewards. Deviation: goals that support nothing are listed on the plan for the stewards rather than on the review list. Tested in TestStrategyYouCanTraceThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
