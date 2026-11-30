---
title: "SB-7703: Procedures across departments"
summary: "A procedure that crosses departments, like hire to start, runs as separate pieces with nobody holding the whole."
---

# SB-7703: Procedures across departments

| Field | Value |
|---|---|
| Epic | [E77 The Company Runs on Its Staff](README.md) |
| Wave / slice | W76 / S76.1 |
| Stories | US-77.1 |
| Manual | [`sb-departments(7)`](../../manual/sb-departments.7.md), [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-laws(7)`](../../manual/sb-laws.7.md) |
| Laws | LAW-31, LAW-37, LAW-38 |
| Depends on | SB-7202, SB-7503 |
| Status | Done |

## Why

A procedure that crosses departments, like hire to start, runs as separate pieces with nobody holding the whole.

## Acceptance criteria

- [x] A step may name a role in another space, and one run routes it to that role's agent as its holder
- [x] Each step sees only the run's cites its person can open, and counts the rest
- [x] A step whose role has no working agent becomes an action item for its holder

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Step syntax `[agent role:SPACE/ROLE]`
- [x] Routing that isn't counted as a handoff
- [x] Cite narrowing per step
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [29-jobs-reach-run.md](../../docs/29-jobs-reach-run.md#the-twenty-features).

2026-11-30: built. Step syntax `[agent role:SPACE/ROLE]` (`ProcedureStep.Elsewhere`, `Action.Elsewhere`), `elsewhereOwner` at the run's start, `elsewhereScope` in `advanceRun` (asked as that role's agent's person in its space, guarded by that space's rules), the run's result showing a step done elsewhere only where the run's person can open every cite. Tested in TestAStepCanBeDoneInAnotherDepartment; a cell test across departments waits for a procedure fixture with its five gate cases in two spaces.

2026-11-30: the cell test across departments is TestFinishTheStaffThroughARunningCell (SB-7806).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
