---
title: "SB-8401: The team's day on screen"
summary: "The stand-up, promised times, where work waits and a project's work have endpoints but no screens."
---

# SB-8401: The team's day on screen

| Field | Value |
|---|---|
| Epic | [E84 The Team on One Page](README.md) |
| Wave / slice | W83 / S83.1 |
| Stories | US-84.1 |
| Manual | [`sb-ask(3)`](../../manual/sb-ask.3.md), [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-29, LAW-32, LAW-35, LAW-44 (proposed) |
| Depends on | SB-8301, SB-8302, SB-8303, SB-8306 |
| Status | Done |

## Why

The stand-up, promised times, where work waits and a project's work have endpoints but no screens.

## Acceptance criteria

- [x] The head's holder edits and posts the stand-up; no post button with a confidential label
- [x] A requester sees the promised time; a role's page shows promises open, near and missed
- [x] Where work waits and a project's work are screens for operators and leads; no new endpoint

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Stand-up screen
- [x] Promises on the request and role pages
- [x] Where work waits and project screens
- [x] Accessibility tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [32-team-customers-drills.md](../../docs/32-team-customers-drills.md#the-twenty-features).

2026-12-02: built. Web `Team.tsx`: `StandupPost` on a `standup` thread in the holder's queue (`SavedThread.Dept/Label`, no post for a confidential or restricted label), `FrontDoor` on the Questions tab with `promised_hours`, `promised by` on a request in both queues, `PromisesCard` on the space's home, `WhereWorkWaits` on the console's agents page, and `ProjectWork` behind Show its work for a project's lead. No new endpoint. Tested in web `onepage.test.tsx`.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
