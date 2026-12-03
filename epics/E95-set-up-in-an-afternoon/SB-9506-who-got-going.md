---
title: "SB-9506: See who got going"
summary: "Nobody running a rollout can tell who got going and who stalled."
---

# SB-9506: See who got going

| Field | Value |
|---|---|
| Epic | [E95 Set Up in an Afternoon](README.md) |
| Wave / slice | W94 / S94.2 |
| Stories | US-95.2 |
| Manual | [`sb-observability(7)`](../../manual/sb-observability.7.md), [`sb-admin(3)`](../../manual/sb-admin.3.md) |
| Laws | LAW-09 |
| Depends on | SB-3804, SB-3101, SB-9401 |
| Status | Open |

## Why

Nobody running a rollout can tell who got going and who stalled.

## Acceptance criteria

- [ ] Per space with at least five members: signed in, asked, opened a cite, saved, came back in week two, over 30 days
- [ ] The guide's completion rate, and what new members found nothing on, for stewards
- [ ] Counts only: no response holds a person's id; smaller spaces grouped as other

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] The funnel report
- [ ] The console card and the report line
- [ ] Tests over the fixture's traces
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-03: proposed. The full description is in [35-learn-setup-sturdy.md](../../docs/35-learn-setup-sturdy.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
