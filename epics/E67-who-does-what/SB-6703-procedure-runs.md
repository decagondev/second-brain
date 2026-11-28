---
title: "SB-6703: Procedures you run"
summary: "A procedure can be read and summarised, but nobody can run it as a checklist with the steps ticked by the people who do them."
---

# SB-6703: Procedures you run

| Field | Value |
|---|---|
| Epic | [E67 Who Does What](README.md) |
| Wave / slice | W66 / S66.2 |
| Stories | US-67.2 |
| Manual | [`sb-departments(7)`](../../manual/sb-departments.7.md), [`sb-api(3)`](../../manual/sb-api.3.md) |
| Laws | LAW-01, LAW-26 |
| Depends on | SB-4203, SB-6702 |
| Status | Open |

## Why

A procedure can be read and summarised, but nobody can run it as a checklist with the steps ticked by the people who do them.

## Acceptance criteria

- [ ] A document with `type: procedure` and numbered steps can be started; each step becomes an action item for its role's holders, pinned to that version
- [ ] A step marked `after: N` can't be ticked before step N, and each step may carry a note
- [ ] `GET /v1/runs/ID` lists who did what and when

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] `ask.ParseProcedure` and runs
- [ ] Steps as action items
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: planned.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
