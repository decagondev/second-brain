---
title: "SB-8605: Demand ahead"
summary: "Nobody knows which roles will run out of hands next month."
---

# SB-8605: Demand ahead

| Field | Value |
|---|---|
| Epic | [E86 Drill the Company](README.md) |
| Wave / slice | W85 / S85.2 |
| Stories | US-86.2 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-14, LAW-35, LAW-44 (proposed) |
| Depends on | SB-7507, SB-8007, SB-8104 |
| Status | Open |

## Why

Nobody knows which roles will run out of hands next month.

## Acceptance criteria

- [ ] Each role's next four weeks forecast by code from the last 13 weeks and known dates, with its inputs
- [ ] A role whose forecast passes its capacity is flagged and added to where to hire and quarterly planning

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Forecast
- [ ] Capacity flag
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [32-team-customers-drills.md](../../docs/32-team-customers-drills.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
