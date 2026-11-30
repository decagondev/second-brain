---
title: "SB-7702: From the plan to the work"
summary: "An off-track goal on the plan has no work behind it until someone notices and asks."
---

# SB-7702: From the plan to the work

| Field | Value |
|---|---|
| Epic | [E77 The Company Runs on Its Staff](README.md) |
| Wave / slice | W76 / S76.1 |
| Stories | US-77.1 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-departments(7)`](../../manual/sb-departments.7.md) |
| Laws | LAW-14, LAW-26, LAW-38 |
| Depends on | SB-6903, SB-6904, SB-6906, SB-7301 |
| Status | Done |

## Why

An off-track goal on the plan has no work behind it until someone notices and asks.

## Acceptance criteria

- [x] Each Monday code lists off-track key results and early warnings that no open work item serves
- [x] The orchestrator drafts a plan for each, citing the goal, for its owner to run, edit or dismiss
- [x] Nothing runs by itself, and a dismissed one isn't drafted again for 4 weeks

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Weekly listing in the notify job
- [x] Drafted plans citing their goal
- [x] Dismissal memory of 4 weeks
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [29-jobs-reach-run.md](../../docs/29-jobs-reach-run.md#the-twenty-features).

2026-11-30: built. `Legwork.DraftFromPlan` on Mondays (a target whose metric is off target, no plan for it in `PlanQuietDays`), `draftFor` from the target's name only, `WorkPlan.Serves`, `DismissPlan`, `POST /v1/orchestrator/plans/ID/dismiss`; a plan drafted for its owner is theirs to see and run without being an operator (`ownPlan`, `Plans`). Early warnings without a metric off target aren't drafted for yet. Tested in TestTheCompanyRunsOnItsStaffThroughARunningCell.

2026-11-30: early warnings get plans drafted too (SB-7803).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
