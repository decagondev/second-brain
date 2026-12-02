---
title: "SB-8603: Who covers whom"
summary: "Nobody sees which roles stop when one person is away."
---

# SB-8603: Who covers whom

| Field | Value |
|---|---|
| Epic | [E86 Drill the Company](README.md) |
| Wave / slice | W85 / S85.1 |
| Stories | US-86.1 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-api(3)`](../../manual/sb-api.3.md) |
| Laws | LAW-35, LAW-44 (proposed) |
| Depends on | SB-8004, SB-7302, SB-7506 |
| Status | Done |

## Why

Nobody sees which roles stop when one person is away.

## Acceptance criteria

- [x] Each role shows its cover in order: holder, delegate, agent and level, head
- [x] A role where one absence stops work is flagged on the chart and the staffing list, and a drill checks it

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Cover by code
- [x] Flags
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [32-team-customers-drills.md](../../docs/32-team-customers-drills.md#the-twenty-features).

2026-12-02: built. `CoverOf` at `GET /v1/spaces/NAME/cover` (`CoverLine.Single`), web `CoverCard` on the space's home; the quarterly drill drills a single role first. Tested in TestDrillTheCompanyThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
