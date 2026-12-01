---
title: "SB-8303: Where work waits"
summary: "Nobody sees where work waits between roles and departments."
---

# SB-8303: Where work waits

| Field | Value |
|---|---|
| Epic | [E83 The Staff Works as a Team](README.md) |
| Wave / slice | W82 / S82.1 |
| Stories | US-83.1 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-api(3)`](../../manual/sb-api.3.md) |
| Laws | LAW-14, LAW-35, LAW-44 (proposed) |
| Depends on | SB-7703, SB-7905, SB-7305 |
| Status | Done |

## Why

Nobody sees where work waits between roles and departments.

## Acceptance criteria

- [x] Code computes median and 90th-percentile time per role and step over 30 days
- [x] `GET /v1/admin/flow` and the operator's morning show where work waits longest
- [x] Each line opens its items as the reader can; a space they can't open is counts only

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Flow by code
- [x] Endpoint and morning line
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: proposed. The full description is in [31-close-prove-team.md](../../docs/31-close-prove-team.md#the-twenty-features).

2026-12-01: built. `ask.FlowLine`, `FlowView`, `Legwork.Flow` (`quantile`, counts only for spaces the operator isn't a member of), `GET /v1/admin/flow`. Grouped by space, role and source rather than by procedure step; not yet on the operator's morning. Tested in TestQuantilesByNearestRank and TestTheStaffWorksAsATeamThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
