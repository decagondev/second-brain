---
title: "SB-8902: Time off moves cover"
summary: "Time off that isn't in a calendar doesn't move cover."
---

# SB-8902: Time off moves cover

| Field | Value |
|---|---|
| Epic | [E89 One Workforce](README.md) |
| Wave / slice | W88 / S88.1 |
| Stories | US-89.1 |
| Manual | [`sb-connector(3)`](../../manual/sb-connector.3.md), [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-35, LAW-38, LAW-44 |
| Depends on | SB-8901, SB-8004, SB-8202, SB-8603 |
| Status | Done |

## Why

Time off that isn't in a calendar doesn't move cover.

## Acceptance criteria

- [x] Time off from the HR system (dates only) feeds cover while you're away
- [x] The promise clock nudges the delegate while the holder is away
- [x] A role nobody covers for those dates is flagged to its head's holder a week ahead

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Time-off reads
- [x] Cover and promises
- [x] Dated single-cover flag
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-twenty-features).

2026-12-02: built. BambooHR `timeoff` (`time_off/whos_out`, next 30 days, `TimeOffLine`, dates only, never the kind of leave), `TimeOffOf`, `awayByHR` in `Stewards.away` (so delegates tap and promises nudge them, as SB-8004), `CoverAhead` in the business tick (a single holder away within 7 days with no delegate and no agent, told to the role it reports to). Tested in TestOneWorkforceThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
