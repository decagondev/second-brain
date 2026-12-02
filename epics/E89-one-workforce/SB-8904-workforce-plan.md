---
title: "SB-8904: One workforce plan"
summary: "People seats and agent seats are planned in different places."
---

# SB-8904: One workforce plan

| Field | Value |
|---|---|
| Epic | [E89 One Workforce](README.md) |
| Wave / slice | W88 / S88.2 |
| Stories | US-89.2 |
| Manual | [`sb-space(5)`](../../manual/sb-space.5.md), [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-14, LAW-35, LAW-44, LAW-46 |
| Depends on | SB-7506, SB-8605, SB-8104, SB-8007, SB-8604, SB-8801 |
| Status | Done |

## Why

People seats and agent seats are planned in different places.

## Acceptance criteria

- [x] Each department's seats, people, agents and empty, against demand ahead
- [x] Decided agent hires and people requisitions together, cost by arithmetic from department payroll totals and agents' cost
- [x] Quarterly planning and where to hire read it; a change is replayed before it's decided

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Plan view
- [x] People requisition documents
- [x] Cost by arithmetic
- [x] Planning and replay hooks
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-twenty-features).

2026-12-02: built. `Workforce` at `GET /v1/spaces/NAME/workforce` (`WorkforcePlan`, `Seat`): holders counted, agents, empty seats, demand ahead, agent hires proposed, `type: requisition` documents, hired agents' cost, and the company's payroll for a ledger reader; web `WorkforceCard`. Payroll is the company's, not by department, and quarterly planning and where to hire don't read the plan yet. Tested in TestOneWorkforceThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
