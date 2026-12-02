---
title: "SB-8606: A drill rhythm and its scorecard"
summary: "Drills don't happen unless someone remembers to run them."
---

# SB-8606: A drill rhythm and its scorecard

| Field | Value |
|---|---|
| Epic | [E86 Drill the Company](README.md) |
| Wave / slice | W85 / S85.2 |
| Stories | US-86.2 |
| Manual | [`sb-space(5)`](../../manual/sb-space.5.md), [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-29, LAW-35, LAW-44 (proposed), LAW-46 (proposed) |
| Depends on | SB-8601, SB-8603, SB-4801, SB-6605, SB-8604 |
| Status | Done |

## Why

Drills don't happen unless someone remembers to run them.

## Acceptance criteria

- [x] Each department drills each quarter by default; `drills: off` stops it
- [x] Results go to the head's holder and operators as a draft, kept by drill and role over time
- [x] Each finding is an issue with a proposed fix, replayed before it's decided

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Drill rhythm
- [x] Scorecard
- [x] Findings to issues
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [32-team-customers-drills.md](../../docs/32-team-customers-drills.md#the-twenty-features).

2026-12-02: built. `DrillRhythm` in the business tick (a quarter's first working days, once per space and quarter), sb-space(5) `drills` (`manifest.Space.Drills`, `Stewards.DrillsOn`), findings to `ProposeIssue` with their fix, the scorecard as `runs` on `GET /v1/spaces/NAME/drills`; web `DrillsCard`. Tested in TestDrillTheCompanyThroughARunningCell and web `drills.test.tsx`.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
