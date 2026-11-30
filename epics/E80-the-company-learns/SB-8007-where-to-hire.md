---
title: "SB-8007: Where an agent would help next"
summary: "Nobody can see which roles would gain most from an agent."
---

# SB-8007: Where an agent would help next

| Field | Value |
|---|---|
| Epic | [E80 The Company Learns](README.md) |
| Wave / slice | W79 / S79.3 |
| Stories | US-80.3 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-api(3)`](../../manual/sb-api.3.md) |
| Laws | LAW-14, LAW-35 |
| Depends on | SB-7501, SB-7207, SB-4805 |
| Status | Open |

## Why

Nobody can see which roles would gain most from an agent.

## Acceptance criteria

- [ ] Each quarter, roles without an agent are ranked by gated procedures, overdue items, waits and declared minutes
- [ ] Each line shows its evidence and a Propose the hire button for the matching job agent
- [ ] A section of quarterly planning and `GET /v1/spaces/NAME/staffing`, computed by code

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Ranking by code
- [ ] Planning section and API
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [30-finish-know-learn.md](../../docs/30-finish-know-learn.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
