---
title: "SB-6607: The meeting closes its own loop"
summary: "What a meeting decided only counts if someone writes it down and closes the issues by hand."
---

# SB-6607: The meeting closes its own loop

| Field | Value |
|---|---|
| Epic | [E66 Run the Week](README.md) |
| Wave / slice | W65 / S65.2 |
| Stories | US-66.2 |
| Manual | [`sb-departments(7)`](../../manual/sb-departments.7.md) |
| Laws | LAW-09, LAW-29 |
| Depends on | SB-6606, SB-4203, SB-3702 |
| Status | Done |

## Why

What a meeting decided only counts if someone writes it down and closes the issues by hand.

## Acceptance criteria

- [x] A transcript or notes linked to a published agenda proposes the issues solved, the decisions made and action items with owners and dates
- [x] Nothing changes until the steward confirms each proposal
- [x] Next week's agenda starts with last week's unconfirmed and unfinished items

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Link a transcript to its agenda
- [x] Proposals and confirm
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: planned.

2026-11-28: built. From the meeting day, transcripts first seen in the week before it to two days after are read once as the steward (`Stewards.Transcript`), and `ask.SolvedIn` proposes the issues they solve (`Issue.Proposed`) for a steward to confirm; decisions and action items are drafted as for any transcript. The next agenda opens with what is proposed and unconfirmed. A transcript is linked by its timing, not by naming the agenda.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
