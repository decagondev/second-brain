---
title: "SB-7704: Stop and undo everything an agent did"
summary: "When an agent goes wrong, its acts have to be found and undone one by one."
---

# SB-7704: Stop and undo everything an agent did

| Field | Value |
|---|---|
| Epic | [E77 The Company Runs on Its Staff](README.md) |
| Wave / slice | W76 / S76.2 |
| Stories | US-77.2 |
| Manual | [`sb-kill-switches(7)`](../../manual/sb-kill-switches.7.md), [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-laws(7)`](../../manual/sb-laws.7.md) |
| Laws | LAW-05, LAW-10, LAW-41 (proposed) |
| Depends on | SB-4702, SB-7403, SB-4604 |
| Status | Done |

## Why

When an agent goes wrong, its acts have to be found and undone one by one.

## Acceptance criteria

- [x] **Stop this agent** pauses it everywhere, stops every held act and lists its acts in a window with receipts
- [x] **Undo all** undoes each undoable act through the tool bus with a receipt, and lists the rest with whom to tell
- [x] Every level drops to 0 and an incident-review draft opens, all within 60 seconds

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] **Stop this agent** and **Undo all** in the web app and API
- [x] Batch undo through the tool bus
- [x] Incident-review draft with the act list
- [x] LAW-41 law test `laws/law41.go`
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [29-jobs-reach-run.md](../../docs/29-jobs-reach-run.md#the-twenty-features).

2026-11-30: built. `ask.PlanStop`, `StopReport`, `Stewards.StopAgent`, `UndoAll`, `stopper`, `dropAgent`, `Stewards.PauseAgent` (`Cell.pauseEverywhere`), `POST /v1/agents/stop/AGENT` and `POST /v1/agents/undo-all/AGENT` (under /v1/agents/stop/ rather than /v1/agents/AGENT/stop, which the mux can't tell from /v1/agents/cases/ID), audit `agent_stopped` and `agent_undone`, a review note in the caller's queue (not an incident-review draft yet). LAW-41 `laws/law41.go`. Tested in TestLAW41_AnAgentsActsAreStoppedAndUndoneTogether, TestSelfAStopThatMissesAnActIsCaught and TestTheCompanyRunsOnItsStaffThroughARunningCell.

2026-11-30: Stop this agent now opens an incident-review draft (SB-7805).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
