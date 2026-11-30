---
title: "SB-8104: Where to hire, in quarterly planning"
summary: "The staffing list isn't in quarterly planning, and operators can't see it across spaces."
---

# SB-8104: Where to hire, in quarterly planning

| Field | Value |
|---|---|
| Epic | [E81 Close the Loops](README.md) |
| Wave / slice | W80 / S80.2 |
| Stories | US-81.2 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-api(3)`](../../manual/sb-api.3.md) |
| Laws | LAW-14, LAW-35 |
| Depends on | SB-8007, SB-4805 |
| Status | Done |

## Why

The staffing list isn't in quarterly planning, and operators can't see it across spaces.

## Acceptance criteria

- [x] The staffing list is a section of each space's quarterly planning view
- [x] `GET /v1/admin/staffing` ranks it across spaces for operators
- [x] A space the reader can't count shows as counts only

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Planning section
- [x] Company-wide list for operators
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: proposed. The full description is in [31-close-prove-team.md](../../docs/31-close-prove-team.md#the-twenty-features).

2026-11-30: built. `StaffingLine.Space`, `staffing` without the steward check, `PlanningResponse.Staffing`, `Legwork.CompanyStaffing` and `GET /v1/admin/staffing` with `StaffingCount` for spaces the operator isn't a member of. Tested in TestCloseTheLoopsThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
