---
title: "SB-6706: Procedures that drift"
summary: "A procedure that people keep doing differently is never corrected at its source."
---

# SB-6706: Procedures that drift

| Field | Value |
|---|---|
| Epic | [E67 Who Does What](README.md) |
| Wave / slice | W66 / S66.2 |
| Stories | US-67.2 |
| Manual | [`sb-departments(7)`](../../manual/sb-departments.7.md) |
| Laws | LAW-16, LAW-28 |
| Depends on | SB-6703, SB-5201 |
| Status | Done |

## Why

A procedure that people keep doing differently is never corrected at its source.

## Acceptance criteria

- [x] A step skipped or carrying a note in three of the last five runs proposes an edit to the procedure's owner, with the runs as evidence
- [x] Two skips propose nothing
- [x] Nothing is written to the source

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Drift check
- [x] Suggested edit with evidence
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: planned.

2026-11-28: built. `ask.Drift` over a procedure's last 5 finished runs and `DriftNotes`; `Stewards.ProposeStepEdits` puts a suggested edit (`DraftEdit`, agent `procedure-drift`) in the procedure owner's queue, once a version and step, with the counts and notes. Drafted by code rather than through `SuggestEdit`, which composes with a model.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
