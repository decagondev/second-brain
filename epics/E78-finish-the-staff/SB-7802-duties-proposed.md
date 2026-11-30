---
title: "SB-7802: Undocumented duties proposed to their holder"
summary: "A responsibility with nothing written down shows as a gap, and nobody is asked to write it down."
---

# SB-7802: Undocumented duties proposed to their holder

| Field | Value |
|---|---|
| Epic | [E78 Finish the Staff](README.md) |
| Wave / slice | W77 / S77.1 |
| Stories | US-78.1 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-space(5)`](../../manual/sb-space.5.md) |
| Laws | LAW-14, LAW-29 |
| Depends on | SB-7502, SB-4003, SB-7206 |
| Status | Done |

## Why

A responsibility with nothing written down shows as a gap, and nobody is asked to write it down.

## Acceptance criteria

- [x] A `gap` responsibility is proposed once to its holder as a procedure draft by `sop-steps`, citing its precedents
- [x] Nothing changes until the holder publishes it; publishing moves coverage once the gate passes
- [x] A dismissed proposal isn't made again for 90 days

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Gap sweep in the business tick
- [x] `sop-steps` draft with the responsibility and precedents
- [x] Dismiss and quiet period
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [30-finish-know-learn.md](../../docs/30-finish-know-learn.md#the-twenty-features).

2026-11-30: built. `ask.ProposeDuties` on Mondays (`coverage` gaps, one active holder, `sop-steps` else `ask`, `DraftProcedure`, `DutyTitle`, `dutyName`, `dutyProposed` with `DutyQuietDays` 90), published with `type: procedure`, `name:` and `owner:` through `noteFront`. Tested in TestDutiesAreProposedOnce and TestFinishTheStaffThroughARunningCell. The draft sits in the space's steward queue, so a holder who isn't a steward of the space can see it but publishing it is a steward's, as for every note.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
