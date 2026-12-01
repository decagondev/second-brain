---
title: "SB-8306: Staff a project"
summary: "A project across departments has to gather its staff and work by hand."
---

# SB-8306: Staff a project

| Field | Value |
|---|---|
| Epic | [E83 The Staff Works as a Team](README.md) |
| Wave / slice | W82 / S82.2 |
| Stories | US-83.2 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-space(5)`](../../manual/sb-space.5.md) |
| Laws | LAW-29, LAW-35, LAW-37 |
| Depends on | SB-4801, SB-7302 |
| Status | Done |

## Why

A project across departments has to gather its staff and work by hand.

## Acceptance criteria

- [x] A project names its roles from each department, its lead and an end date
- [x] Its items are tagged and shown together as each reader can open them; nothing widens
- [x] When it ends its tags drop and its rhythms stop

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Project roles and lead
- [x] Tagged items
- [x] End of project
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: proposed. The full description is in [31-close-prove-team.md](../../docs/31-close-prove-team.md#the-twenty-features).

2026-12-01: built. `Project.Roles/Ends`, `ProjectInput.Roles/Ends`, `Rhythms.projectStaff`, `ProjectWork` at `GET /v1/projects/ID/work`, worked out when read, so closing a project or passing its end drops its work. Tested in TestTheStaffWorksAsATeamThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
