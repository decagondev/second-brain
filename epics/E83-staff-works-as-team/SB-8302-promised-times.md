---
title: "SB-8302: Promised times for requests"
summary: "A request through the front door has no promised time, and nothing happens as one runs late."
---

# SB-8302: Promised times for requests

| Field | Value |
|---|---|
| Epic | [E83 The Staff Works as a Team](README.md) |
| Wave / slice | W82 / S82.1 |
| Stories | US-83.1 |
| Manual | [`sb-space(5)`](../../manual/sb-space.5.md), [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-35, LAW-38, LAW-44 (proposed) |
| Depends on | SB-4507, SB-7905, SB-3404 |
| Status | Done |

## Why

A request through the front door has no promised time, and nothing happens as one runs late.

## Acceptance criteria

- [x] A responsibility may promise `answer_within:` working hours, shown to the requester
- [x] At 75% the item goes to the holder or delegate; missed, it climbs to the head's holder, never reassigned
- [x] The monthly review shows each role's share kept

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] `answer_within:`
- [x] Nudge and climb
- [x] Review line
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: proposed. The full description is in [31-close-prove-team.md](../../docs/31-close-prove-team.md#the-twenty-features).

2026-12-01: built. `[within: 8h]` (`Responsibility.Within`), `AddWorkingHours` (09:00 to 17:00, weekdays), `promiseHours`, `Stewards.Promises` in the business tick (`WorkItem.PromisedBy/Nudged/Climbed`, `withDelegates`, `managersOf`), `DoorResponse.PromisedHours`, `PromisesOf` at `GET /v1/spaces/NAME/promises`. A promise is kept on work items; a request to a role whose agent isn't working stays a question, with the space's service levels (SB-4507). Tested in TestWorkingHoursSkipEveningsAndWeekends, TestAResponsibilityPromisesWithinHours and TestTheStaffWorksAsATeamThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
