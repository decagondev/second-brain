---
title: "SB-7402: Autonomy you earn"
summary: "There is no way to tell when an agent is ready to do more, or to take it back when it slips."
---

# SB-7402: Autonomy you earn

| Field | Value |
|---|---|
| Epic | [E74 Agents That Act](README.md) |
| Wave / slice | W73 / S73.1 |
| Stories | US-74.1 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-14, LAW-39 |
| Depends on | SB-4701, SB-7307, SB-7401 |
| Status | Done |

## Why

There is no way to tell when an agent is ready to do more, or to take it back when it slips.

## Acceptance criteria

- [x] Each head has a level per action: draft, act after one tap, act within a grant
- [x] Code proposes the next level from 4 weeks of value numbers and a rehearsal; only a person moves it up
- [x] A rule block, an undo, a doubled discard rate or a failed gate drops it to draft at once

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Levels on the head's record
- [x] Weekly proposal by code
- [x] Drop-back triggers
- [x] Tests
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned. The full description is in [28-book-orchestrate-act.md](../../docs/28-book-orchestrate-act.md#the-twenty-features).

2026-11-29: built. `ask.Autonomy`, `LevelOf`, `SetLevel` at `PUT /v1/me/agents/SPACE/ROLE/level` (one up at a time, never past a tool's most), `NumbersOf` and `AutonomyNumbers.Earned` (20 acts, every one of 4 weeks, 90% run and not undone, no block or undo, rehearsal at 85%), `ProposeLevels` each Monday in the business tick, `dropLevel` on a rule's block or an undo, `DropHead` on a doubled discard rate (`DoubledDiscards`) or a failed procedure gate; `cell_docs` kind `autonomy`. Tested in TestLAW39_ActingIsGrantedNeverAssumed and TestAgentsThatActThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
