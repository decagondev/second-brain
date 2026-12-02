---
title: "SB-8402: Growing the staff on screen"
summary: "The business case and staffing in bulk have endpoints but no screens."
---

# SB-8402: Growing the staff on screen

| Field | Value |
|---|---|
| Epic | [E84 The Team on One Page](README.md) |
| Wave / slice | W83 / S83.1 |
| Stories | US-84.1 |
| Manual | [`sb-ask(3)`](../../manual/sb-ask.3.md), [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-14, LAW-35, LAW-39 |
| Depends on | SB-8304, SB-8305 |
| Status | Done |

## Why

The business case and staffing in bulk have endpoints but no screens.

## Acceptance criteria

- [x] The hiring proposal shows its business case and, at probation's end, the actuals beside it
- [x] A department's hires are proposed and decided on one screen, a failed agent shown as left out

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Business case on the proposal
- [x] Batch hire screen
- [x] Accessibility tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [32-team-customers-drills.md](../../docs/32-team-customers-drills.md#the-twenty-features).

2026-12-02: built. Web `HiresCard` on the space's home: proposed hirings with their checks and business case (`CaseView`), Hire and Don't hire, Decide the batch, and the forecast beside the actuals after probation. Tested in web `onepage.test.tsx`.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
