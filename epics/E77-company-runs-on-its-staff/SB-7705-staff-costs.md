---
title: "SB-7705: What the AI staff costs and saves"
summary: "Nobody can say what the AI staff costs against what it saves."
---

# SB-7705: What the AI staff costs and saves

| Field | Value |
|---|---|
| Epic | [E77 The Company Runs on Its Staff](README.md) |
| Wave / slice | W76 / S76.2 |
| Stories | US-77.2 |
| Manual | [`sb-admin(3)`](../../manual/sb-admin.3.md), [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-observability(7)`](../../manual/sb-observability.7.md) |
| Laws | LAW-14, LAW-35 |
| Depends on | SB-6805, SB-7306, SB-3505 |
| Status | Done |

## Why

Nobody can say what the AI staff costs against what it saves.

## Acceptance criteria

- [x] Cost, tool calls, items done, accepted unedited, minutes saved and cost per accepted item, by department and agent, each month
- [x] A section of the business review and `GET /v1/admin/staff/costs`, computed by code, with the savings method shown
- [x] An agent whose cost per accepted item doubles is flagged to its owner once

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Monthly rollup by department and agent
- [x] `GET /v1/admin/staff/costs`
- [x] Business review section
- [x] Doubling flag
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [29-jobs-reach-run.md](../../docs/29-jobs-reach-run.md#the-twenty-features).

2026-11-30: built. `ask.StaffRow`, `StaffCosts`, `staffRows`, `DoubledRows`, `StaffMethod`, `GET /v1/admin/staff/costs`, the business review's **AI staff** section (`ReviewStaff`). The doubled flag is on the books; telling the owner by notice waits. Tested in TestDoubledCostIsFlagged and TestTheCompanyRunsOnItsStaffThroughARunningCell.

2026-11-30: the owner is told once a month (SB-7804).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
