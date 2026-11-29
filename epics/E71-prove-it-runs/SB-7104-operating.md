---
title: "SB-7104: Is the system running?"
summary: "A leader can't see which teams have stopped holding their meeting or reviewing their risks."
---

# SB-7104: Is the system running?

| Field | Value |
|---|---|
| Epic | [E71 Prove It Runs](README.md) |
| Wave / slice | W70 / S70.2 |
| Stories | US-71.2 |
| Manual | [`sb-departments(7)`](../../manual/sb-departments.7.md), [`sb-api(3)`](../../manual/sb-api.3.md) |
| Laws | LAW-24, LAW-30, LAW-35 |
| Depends on | SB-6603, SB-4503, SB-5006 |
| Status | Open |

## Why

A leader can't see which teams have stopped holding their meeting or reviewing their risks.

## Acceptance criteria

- [ ] `GET /v1/spaces/NAME/operating` shows each part's share and count for the quarter, computed by code
- [ ] A department sees its teams as rows, and the leader's and admin's weeks quote what fell
- [ ] Nothing names a person

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] The measures
- [ ] The view and the weeks' lines
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
