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
| Status | Open |

## Why

In a cell with information barriers every agent act is refused, because its target can't be placed.

## Acceptance criteria

- [ ] Every tool in the registry places its target by code (`toolbus.Placer`)
- [ ] An act across a barrier from its person or its agent's space is refused `EPERM`, the barrier named to operators only
- [ ] A target that can't be placed is still refused, and LAW-22 stays green with acts

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] `toolbus.Placer` for each registry tool
- [ ] Barrier check on the tool bus for acts
- [ ] Operator-only reason
- [ ] LAW-22 law test extended to acts
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [29-jobs-reach-run.md](../../docs/29-jobs-reach-run.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
