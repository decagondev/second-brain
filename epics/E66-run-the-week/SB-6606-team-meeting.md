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
| Status | Open |

## Why

A team's standing weekly meeting has no agenda unless someone writes it.

## Acceptance criteria

- [ ] A built-in `team-meeting` rhythm drafts, the working day before the space's `meeting` day, an agenda of red metrics, goals at risk, headlines, top issues and action items due
- [ ] Each line is cited or counted, and the steward edits and publishes it; a skill may rename or reorder the sections
- [ ] A space with no `meeting` gets nothing

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] sb-space(5) `meeting`
- [ ] The `team-meeting` rhythm and agenda drafter
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: planned.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
