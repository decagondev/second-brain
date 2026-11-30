---
title: "SB-7601: Acts in cells with barriers"
summary: "In a cell with information barriers every agent act is refused, because its target can't be placed."
---

# SB-7601: Acts in cells with barriers

| Field | Value |
|---|---|
| Epic | [E76 Act Wherever the Work Is](README.md) |
| Wave / slice | W75 / S75.1 |
| Stories | US-76.1 |
| Manual | [`sb-spaces(7)`](../../manual/sb-spaces.7.md), [`sb-actions(3)`](../../manual/sb-actions.3.md), [`sb-laws(7)`](../../manual/sb-laws.7.md) |
| Laws | LAW-03, LAW-22, LAW-39 |
| Depends on | SB-7405, SB-804 |
| Status | Done |

## Why

In a cell with information barriers every agent act is refused, because its target can't be placed.

## Acceptance criteria

- [x] Every tool in the registry places its target by code (`toolbus.Placer`)
- [x] An act across a barrier from its person or its agent's space is refused `EPERM`, the barrier named to operators only
- [x] A target that can't be placed is still refused, and LAW-22 stays green with acts

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] `toolbus.Placer` for each registry tool
- [x] Barrier check on the tool bus for acts
- [x] Operator-only reason
- [x] LAW-22 law test extended to acts
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [29-jobs-reach-run.md](../../docs/29-jobs-reach-run.md#the-twenty-features).

2026-11-30: built. `ask.placeAct` and `AgentAct.Place` (a request by its question, a step by its action item, a chat post by `Stewards.ChannelSpace`, else the act's own space), `toolbus.OwnAct.Place` and `PlacedPrefix`, `barrier.SpaceTarget` placing `space:NAME` by the space's id with the person's groups as owners; the blanket refusal in barrier cells is gone. Tested in TestLAW22_AgentActsStayOnTheirSideOfABarrier, TestSelf_AgentActsLawCatchesBadPlacement and TestActWhereverTheWorkIsThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
