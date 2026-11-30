---
title: "SB-8001: Procedures that get better"
summary: "Steps people edit, skip or redo every run stay in the procedure as written."
---

# SB-8001: Procedures that get better

| Field | Value |
|---|---|
| Epic | [E80 The Company Learns](README.md) |
| Wave / slice | W79 / S79.1 |
| Stories | US-80.1 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-evals(7)`](../../manual/sb-evals.7.md) |
| Laws | LAW-14, LAW-29 |
| Depends on | SB-7202, SB-7207, SB-4003 |
| Status | Done |

## Why

Steps people edit, skip or redo every run stay in the procedure as written.

## Acceptance criteria

- [x] Each month, a step edited, skipped, overridden or failing its check in at least 3 runs gets a drafted change
- [x] The change cites those runs and goes to the procedure's owner
- [x] Publishing reruns the gate; the changed step runs as a draft until it passes

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Run statistics per step
- [x] `sop-steps` change draft
- [x] Gate rerun on publish
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [30-finish-know-learn.md](../../docs/30-finish-know-learn.md#the-twenty-features).

2026-11-30: built. `ask.ProcedureChanges` on the month's first days (`MinStepRuns`, a step skipped or asked about by `WorkItem.Answered` or an action's `Skipped`), `DraftProcedureChange` in the space's queue by code, not the `sop-steps` agent: it names the step and the runs, and the owner writes the change. A new version reruns the gate as any does (SB-7207). Tested in TestTheCompanyLearnsThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
