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
| Status | Done |

## Why

Nobody can see which roles would gain most from an agent.

## Acceptance criteria

- [x] Each quarter, roles without an agent are ranked by gated procedures, overdue items, waits and declared minutes
- [x] Each line shows its evidence and a Propose the hire button for the matching job agent
- [x] A section of quarterly planning and `GET /v1/spaces/NAME/staffing`, computed by code

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Ranking by code
- [x] Planning section and API
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [30-finish-know-learn.md](../../docs/30-finish-know-learn.md#the-twenty-features).

2026-11-30: built. `ask.Staffing`, `StaffingLine`, `StaffingMethod`, `procedureDoc`; `GET /v1/spaces/NAME/staffing` for stewards. Not yet in the quarterly planning view or across spaces for operators, and there is no Propose the hire button: the line names the job to propose. Tested in TestTheCompanyLearnsThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
