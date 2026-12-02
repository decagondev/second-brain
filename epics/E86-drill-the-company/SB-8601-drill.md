---
title: "SB-8601: A drill"
summary: "Nobody finds out where the staff breaks until it breaks."
---

# SB-8601: A drill

| Field | Value |
|---|---|
| Epic | [E86 Drill the Company](README.md) |
| Wave / slice | W85 / S85.1 |
| Stories | US-86.1 |
| Manual | [`sb-space(5)`](../../manual/sb-space.5.md), [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-laws(7)`](../../manual/sb-laws.7.md) |
| Laws | LAW-29, LAW-35, LAW-44 (proposed), LAW-46 (proposed) |
| Depends on | SB-4704, SB-7307 |
| Status | Done |

## Why

Nobody finds out where the staff breaks until it breaks.

## Acceptance criteria

- [x] A scenario of timed events runs the last 30 days' work as sealed shadow runs
- [x] Code reports promises missed, work stuck and where, acts held, knowledge missing and who'd be climbed to, as roles
- [x] The tool bus refuses every write tool in a drill; nothing but the drill's record is kept (LAW-46 law test)

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Scenario format
- [x] Drill runner
- [x] Report
- [x] LAW-46 law test
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [32-team-customers-drills.md](../../docs/32-team-customers-drills.md#the-twenty-features).

2026-12-02: built. `ask/drills.go`: `SimulateDrill` (pure, over copies: `DrillInput`, `DrillRole`, `DrillCase`, `DrillEvent`), `drillInput`, `RunDrill` at `POST /v1/spaces/NAME/drills/DRILL/run`, `StewardQuestion.Drill` as the one record; LAW-46 `laws/law46.go` (TestLAW46_ADrillNeverLeavesItsSandbox, TestSelfADrillThatWritesIsCaught). The drill works the copy by code at each role's hands rather than replaying each request through a model, so it calls no model and no tool at all; rehearsals (SB-7307) keep the model replay. Scenarios are API bodies, not sb-space(5) files. Tested in TestDrillTheCompanyThroughARunningCell, which checks the cell's items and questions are unchanged by a run.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
