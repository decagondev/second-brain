---
title: "SB-7305: The operator's morning"
summary: "An operator has no single place to see what the agents finished and what waits on someone."
---

# SB-7305: The operator's morning

| Field | Value |
|---|---|
| Epic | [E73 One Orchestrator, Every Department](README.md) |
| Wave / slice | W72 / S72.2 |
| Stories | US-73.2 |
| Manual | [`sb-ask(3)`](../../manual/sb-ask.3.md), [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-26, LAW-35 |
| Depends on | SB-7204, SB-7301 |
| Status | Done |

## Why

An operator has no single place to see what the agents finished and what waits on someone.

## Acceptance criteria

- [x] Each working day at 08:00 a brief put together by code lists items done, items waiting with one-tap answers, rules that blocked, spend and items past due
- [x] Each line is checked as the reader; a line they can't open is counted
- [x] No model is called

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Notify kind `operator`
- [x] The brief by code
- [x] One-tap answers
- [x] Tests
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned. The full description is in [28-book-orchestrate-act.md](../../docs/28-book-orchestrate-act.md#the-twenty-features).

2026-11-29: built. `Legwork.MorningBrief` by code at `GET /v1/orchestrator/brief`, `BriefText`, `Cell.mornings` in the business tick each working day after 08:00, notify kind `operator`, web `MorningBrief` with **Go on**. Tested in TestOneOrchestratorThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
