---
title: "SB-7304: Heads hand work across"
summary: "Work that needs two departments either stalls in one or bounces between them."
---

# SB-7304: Heads hand work across

| Field | Value |
|---|---|
| Epic | [E73 One Orchestrator, Every Department](README.md) |
| Wave / slice | W72 / S72.1 |
| Stories | US-73.1 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-spaces(7)`](../../manual/sb-spaces.7.md) |
| Laws | LAW-31, LAW-38 |
| Depends on | SB-4502, SB-7204 |
| Status | Done |

## Why

Work that needs two departments either stalls in one or bounces between them.

## Acceptance criteria

- [x] A head may hand an item to another head once, as a linked item carrying only what the receiving person can open
- [x] A second handoff or a loop goes to the holders of both roles
- [x] The chain shows on the board and the control room

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Work item `parent` and `from: handoff`
- [x] Loop and depth check in code
- [x] Chain view
- [x] Tests
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned. The full description is in [28-book-orchestrate-act.md](../../docs/28-book-orchestrate-act.md#the-twenty-features).

2026-11-29: built. `ask.MayHand`, `Stewards.HandWork` at `POST /v1/me/work/ID/hand` (a linked item `from: handoff` with `parent`, `chain` and only the cites the receiving head's person can open), `askBoth` for a second handoff or a loop, the chain on the board, report and control room. Tested in TestLAW38_DelegationIsTwoLevelsAndVisible and TestOneOrchestratorThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
