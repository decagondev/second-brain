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
| Status | Open |

## Why

Time off that isn't in a calendar doesn't move cover.

## Acceptance criteria

- [ ] Time off from the HR system (dates only) feeds cover while you're away
- [ ] The promise clock nudges the delegate while the holder is away
- [ ] A role nobody covers for those dates is flagged to its head's holder a week ahead

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Time-off reads
- [ ] Cover and promises
- [ ] Dated single-cover flag
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
