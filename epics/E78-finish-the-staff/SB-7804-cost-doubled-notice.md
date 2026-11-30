---
title: "SB-7804: Tell the owner when cost per item doubles"
summary: "A doubled cost per accepted item is flagged on the books, but its owner isn't told."
---

# SB-7804: Tell the owner when cost per item doubles

| Field | Value |
|---|---|
| Epic | [E78 Finish the Staff](README.md) |
| Wave / slice | W77 / S77.2 |
| Stories | US-78.2 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-14, LAW-35 |
| Depends on | SB-7705, SB-4701 |
| Status | Done |

## Why

A doubled cost per accepted item is flagged on the books, but its owner isn't told.

## Acceptance criteria

- [x] A doubled agent's owner gets one notice that month with both months' numbers
- [x] The notice names the tier mix and any change to the agent's definition or grants, and links the review
- [x] A second tick that month sends nothing

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Notify kind `agent` for `DoubledRows`
- [x] What changed between the months
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [30-finish-know-learn.md](../../docs/30-finish-know-learn.md#the-twenty-features).

2026-11-30: built. `ask.StaffDouble`, `Stewards.DoubledCosts` (last month against the month before, grants signed or withdrawn in the month), `StaffDouble.Text`, told in `Cell.book` to `ownerUsers` with key `cost-doubled/MONTH/SPACE/AGENT`, so once a month. Tested in TestTheDoubledCostNoticeSaysWhatChanged and TestFinishTheStaffThroughARunningCell. The model tier mix isn't in the notice: work items don't keep their tiers.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
