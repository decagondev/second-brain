---
title: "SB-7803: Plans for early warnings"
summary: "Plans are drafted for off-track key results only, so an early warning waits for someone to notice it."
---

# SB-7803: Plans for early warnings

| Field | Value |
|---|---|
| Epic | [E78 Finish the Staff](README.md) |
| Wave / slice | W77 / S77.1 |
| Stories | US-78.1 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-14, LAW-26, LAW-38 |
| Depends on | SB-7702, SB-6906 |
| Status | Done |

## Why

Plans are drafted for off-track key results only, so an early warning waits for someone to notice it.

## Acceptance criteria

- [x] An early warning no open work item serves gets a drafted plan citing it, for its owner
- [x] Nothing runs before its owner presses Run
- [x] A dismissed plan stays quiet for 4 weeks

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Warnings in `Legwork.DraftFromPlan`
- [x] `WorkPlan.Serves` for a warning
- [x] Cell test
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [30-finish-know-learn.md](../../docs/30-finish-know-learn.md#the-twenty-features).

2026-11-30: built. `PlanItem.Warning` (`early_warning`) from the scorecard row's pace and usual range, and `Legwork.DraftFromPlan` drafting for it, with its own notice. Tested in TestFinishTheStaffThroughARunningCell (on target, outside its usual range).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
