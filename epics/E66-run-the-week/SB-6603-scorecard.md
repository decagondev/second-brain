---
title: "SB-6603: A scorecard per space"
summary: "There's no one view of a team's numbers against their targets."
---

# SB-6603: A scorecard per space

| Field | Value |
|---|---|
| Epic | [E66 Run the Week](README.md) |
| Wave / slice | W65 / S65.1 |
| Stories | US-66.1 |
| Manual | [`sb-api(3)`](../../manual/sb-api.3.md), [`sb-departments(7)`](../../manual/sb-departments.7.md), [`sb-laws(7)`](../../manual/sb-laws.7.md) |
| Laws | LAW-01, LAW-24, LAW-35 |
| Depends on | SB-6602, SB-4106, SB-3905 |
| Status | Done |

## Why

There's no one view of a team's numbers against their targets.

## Acceptance criteria

- [x] `GET /v1/spaces/NAME/scorecard` and the space's home show each metric's last 13 weeks against its target, green or red, with its owner
- [x] A department lists its teams' metrics; a row whose source the viewer can't open is counted, never shown (LAW-35), and small rows are hidden
- [x] **Download** gives a CSV of what the viewer sees

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Scorecard endpoint and home section
- [x] LAW-35 law test
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: planned.

2026-11-28: built. `GET /v1/spaces/NAME/scorecard` (`?format=csv`), `Stewards.Scorecard`, `Agent.MetricRowOf` and `Agent.VisibleMetrics`: a value shows only to someone who can open the metric and every document it was counted from (LAW-35, `laws/law35.go`, with a self-test); web `ScorecardCard` on the space's home. A department lists the metrics of the teams the person belongs to, as goals do, so no team row needs hiding.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
