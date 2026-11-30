---
title: "SB-8106: The tier mix in the cost notice"
summary: "The doubled-cost notice can't say whether a change of model tier caused it: work items don't keep their tiers."
---

# SB-8106: The tier mix in the cost notice

| Field | Value |
|---|---|
| Epic | [E81 Close the Loops](README.md) |
| Wave / slice | W80 / S80.2 |
| Stories | US-81.2 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-35 |
| Depends on | SB-7804, SB-7706, SB-4405 |
| Status | Open |

## Why

The doubled-cost notice can't say whether a change of model tier caused it: work items don't keep their tiers.

## Acceptance criteria

- [ ] A work item keeps the tiers its runs used
- [ ] The doubled-cost notice shows the tier mix for both months
- [ ] The monthly review shows it too

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Tiers on work items
- [ ] Notice and review lines
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: proposed. The full description is in [31-close-prove-team.md](../../docs/31-close-prove-team.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
