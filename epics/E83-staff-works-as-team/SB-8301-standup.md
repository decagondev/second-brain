---
title: "SB-8301: A stand-up for each department"
summary: "A department has no daily picture of what its staff did, what waits and what's stuck."
---

# SB-8301: A stand-up for each department

| Field | Value |
|---|---|
| Epic | [E83 The Staff Works as a Team](README.md) |
| Wave / slice | W82 / S82.1 |
| Stories | US-83.1 |
| Manual | [`sb-space(5)`](../../manual/sb-space.5.md), [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-29, LAW-32, LAW-35, LAW-44 (proposed) |
| Depends on | SB-7507, SB-7302 |
| Status | Done |

## Why

A department has no daily picture of what its staff did, what waits and what's stuck.

## Acceptance criteria

- [x] Each working morning code drafts the stand-up to the head's holder, each line cited
- [x] Posting to the channel is theirs, and never with a confidential label
- [x] sb-space(5) `standup: false` turns it off; it ranks no one

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Stand-up draft
- [x] Channel post
- [x] Setting and tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: proposed. The full description is in [31-close-prove-team.md](../../docs/31-close-prove-team.md#the-twenty-features).

2026-12-01: built. `ask.Standup`, `Stewards.Standups` in the business tick (once a working morning from `StandupHour`, kind `standup` in the head's holder's queue), `standup`, `lastWorkingMorning`; sb-space(5) `standup` (`manifest.Space.Standup`, `wire.standupOf`). Posting it is the holder's, through the existing messages tool. Not yet on the operator's morning. Tested in TestAStandUpSaysNoneForAnEmptyPart and TestTheStaffWorksAsATeamThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
