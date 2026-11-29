---
title: "SB-7403: A hold and an undo"
summary: "An act that runs at once leaves no time to stop a mistake, and nothing to reverse it."
---

# SB-7403: A hold and an undo

| Field | Value |
|---|---|
| Epic | [E74 Agents That Act](README.md) |
| Wave / slice | W73 / S73.1 |
| Stories | US-74.1 |
| Manual | [`sb-approvals(7)`](../../manual/sb-approvals.7.md), [`sb-actions(3)`](../../manual/sb-actions.3.md) |
| Laws | LAW-05, LAW-10, LAW-11 |
| Depends on | SB-7401, SB-7405 |
| Status | Done |

## Why

An act that runs at once leaves no time to stop a mistake, and nothing to reverse it.

## Acceptance criteria

- [x] An act within a grant waits a hold in the fallback's inbox with Stop
- [x] A tool with an undo has Undo for 7 days
- [x] The receipt names the head, its person, the grant, the step, the checks and the cites

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] `hold_minutes` on grants
- [x] Declared undo per tool
- [x] Receipt fields
- [x] Tests
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned. The full description is in [28-book-orchestrate-act.md](../../docs/28-book-orchestrate-act.md#the-twenty-features).

2026-11-29: built. `AgentAct` states `held`, `stopped`, `ran`, `undone`, `hold_minutes` per grant (15 by default, 0 to 1440), `StopAct` audited `DidNotRun`, `SweepActs` in the business tick, `UndoAct` for 7 days where a tool can, the act as its receipt (head, person, grant or tap, step, checks, checker's verdict, cites), `POST /v1/me/acts/ID/stop|undo`, `GET /v1/me/acts`, web `MyAgents` acts with **Do it**, **Stop** and **Undo**. Tested in TestAgentsThatActThroughARunningCell.

2026-11-29: acts run on the tool bus. The hold is the bus's: before `HoldUntil` `toolbus.Bus.RunOwn` refuses (`ErrHeld`, `ENOAPPROVAL`, nothing audited or run), and the person's **Stop** is read from the act's record again just before the tool acts (`OwnAct.Stopped`), so a Stop that races the business tick still wins; the undo is `Bus.UndoOwn` (kill check for the tool's connector, audit row `Executing` with `undo:USER`, `Undo`, the undo's receipt). Tested in TestTheHoldItsStopAndTheKillSwitch, TestAnUndoRunsThroughTheBus and TestAgentsThatActThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
