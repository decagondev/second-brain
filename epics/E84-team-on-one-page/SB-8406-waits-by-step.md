---
title: "SB-8406: Where work waits, step by step"
summary: "Where work waits is grouped by role and source, readiness isn't on the org chart, and what's missing isn't on the review list."
---

# SB-8406: Where work waits, step by step

| Field | Value |
|---|---|
| Epic | [E84 The Team on One Page](README.md) |
| Wave / slice | W83 / S83.2 |
| Stories | US-84.2 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-api(3)`](../../manual/sb-api.3.md) |
| Laws | LAW-14, LAW-35, LAW-44 (proposed) |
| Depends on | SB-8303, SB-7703, SB-8207, SB-8205 |
| Status | Done |

## Why

Where work waits is grouped by role and source, readiness isn't on the org chart, and what's missing isn't on the review list.

## Acceptance criteria

- [x] The flow names a procedure's steps, and its longest wait as a step
- [x] Readiness is drawn on the org chart with its evidence
- [x] The review list has `?section=missing`, ranked by count

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Flow by step
- [x] Readiness on the chart
- [x] Review section
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [32-team-customers-drills.md](../../docs/32-team-customers-drills.md#the-twenty-features).

2026-12-02: built. `FlowView.Steps` (`FlowStep`, `flowSteps` from procedure step actions, timed from the step before), `review?section=missing`, web `RoleReadiness` (How ready) on each role of the chart. Tested in TestTheTeamOnOnePageThroughARunningCell and web `onepage.test.tsx`.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
