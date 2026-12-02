---
title: "SB-8602: Drills from what went wrong"
summary: "Drills have to be written by hand."
---

# SB-8602: Drills from what went wrong

| Field | Value |
|---|---|
| Epic | [E86 Drill the Company](README.md) |
| Wave / slice | W85 / S85.1 |
| Stories | US-86.1 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-14, LAW-29 |
| Depends on | SB-8601, SB-7805, SB-6906, SB-8206 |
| Status | Done |

## Why

Drills have to be written by hand.

## Acceptance criteria

- [x] Five built-in drills come with every cell
- [x] Scenarios are drafted from incident reviews, early warnings and capture gaps; a steward confirms one before it runs

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Built-in drills
- [x] Drafted scenarios
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [32-team-customers-drills.md](../../docs/32-team-customers-drills.md#the-twenty-features).

2026-12-02: built. `BuiltInDrills` (five, on the space's own roles), `draftedDrills` from incident briefs and reviews naming a vendor and from roles that changed hands, `ConfirmDrill` at `POST /v1/spaces/NAME/drills`; a drafted drill runs only once kept. Tested in TestDrillTheCompanyThroughARunningCell and web `drills.test.tsx`.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
