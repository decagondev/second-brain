---
title: "SB-6606: The weekly team meeting"
summary: "A team's standing weekly meeting has no agenda unless someone writes it."
---

# SB-6606: The weekly team meeting

| Field | Value |
|---|---|
| Epic | [E66 Run the Week](README.md) |
| Wave / slice | W65 / S65.2 |
| Stories | US-66.2 |
| Manual | [`sb-space(5)`](../../manual/sb-space.5.md), [`sb-departments(7)`](../../manual/sb-departments.7.md) |
| Laws | LAW-14, LAW-29 |
| Depends on | SB-6605, SB-4801, SB-4601 |
| Status | Done |

## Why

A team's standing weekly meeting has no agenda unless someone writes it.

## Acceptance criteria

- [x] A built-in `team-meeting` rhythm drafts, the working day before the space's `meeting` day, an agenda of red metrics, goals at risk, headlines, top issues and action items due
- [x] Each line is cited or counted, and the steward edits and publishes it; a skill may rename or reorder the sections
- [x] A space with no `meeting` gets nothing

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] sb-space(5) `meeting`
- [x] The `team-meeting` rhythm and agenda drafter
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: planned.

2026-11-28: built. sb-space(5) `meeting: DAY` (a weekday, simpler than a map), `Stewards.DraftAgenda` drafts by code, as the first active steward, the working day before after 08:00: still open, metrics off target, goals at risk, headlines, issues and action items due, each line cited or counted; published under `notes/NAME/meetings/`. Deviation: sections aren't renamed by a skill yet.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
