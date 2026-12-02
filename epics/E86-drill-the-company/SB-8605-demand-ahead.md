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
| Status | Done |

## Why

Nobody knows which roles will run out of hands next month.

## Acceptance criteria

- [x] Each role's next four weeks forecast by code from the last 13 weeks and known dates, with its inputs
- [x] A role whose forecast passes its capacity is flagged and added to where to hire and quarterly planning

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Forecast
- [x] Capacity flag
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [32-team-customers-drills.md](../../docs/32-team-customers-drills.md#the-twenty-features).

2026-12-02: built. `ForecastDemand` (pure), `Demand` at `GET /v1/spaces/NAME/demand`, web `DemandCard`. Known dates are the month's end, from the role's own month-end weeks; key dates and project ends aren't added yet. Not yet a line in the staffing list or planning. Tested in TestDrillTheCompanyThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
