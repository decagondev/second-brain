---
title: "SB-8107: Holders publish their own duties"
summary: "A role holder who isn't a steward can see a duty draft for their own role but can't publish it."
---

# SB-8107: Holders publish their own duties

| Field | Value |
|---|---|
| Epic | [E81 Close the Loops](README.md) |
| Wave / slice | W80 / S80.2 |
| Stories | US-81.2 |
| Manual | [`sb-spaces(7)`](../../manual/sb-spaces.7.md), [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-05, LAW-29 |
| Depends on | SB-7802, SB-1705, SB-7207 |
| Status | Done |

## Why

A role holder who isn't a steward can see a duty draft for their own role but can't publish it.

## Acceptance criteria

- [x] A role's active holder may publish a procedure naming only their own role in its space
- [x] The gate runs before any agent uses it; the stewards are told once and may retire it
- [x] Every other note stays a steward's to publish

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Holder publish check
- [x] Stewards' notice
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: proposed. The full description is in [31-close-prove-team.md](../../docs/31-close-prove-team.md#the-twenty-features).

2026-11-30: built. `stewardFor` and `DutyOwner` in `reply` and `Note` (the holder added to both sides of the note tool's steward check for that one draft), `tellDutyPublished` (kind `duty-published`), `MyRole.Duties`; web `DutiesCard`. Tested in TestOnlyTheOwnerOfADutyDraftPublishesIt, TestCloseTheLoopsThroughARunningCell and web `close.test.tsx`.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
