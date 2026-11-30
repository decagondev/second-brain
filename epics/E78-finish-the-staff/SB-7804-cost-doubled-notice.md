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
| Status | Open |

## Why

A doubled cost per accepted item is flagged on the books, but its owner isn't told.

## Acceptance criteria

- [ ] A doubled agent's owner gets one notice that month with both months' numbers
- [ ] The notice names the tier mix and any change to the agent's definition or grants, and links the review
- [ ] A second tick that month sends nothing

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Notify kind `agent` for `DoubledRows`
- [ ] What changed between the months
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [30-finish-know-learn.md](../../docs/30-finish-know-learn.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
