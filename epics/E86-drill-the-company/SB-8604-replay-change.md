---
title: "SB-8604: Replay a change"
summary: "A reorg, procedure change, grant or staffing batch is decided without seeing what it would change."
---

# SB-8604: Replay a change

| Field | Value |
|---|---|
| Epic | [E86 Drill the Company](README.md) |
| Wave / slice | W85 / S85.2 |
| Stories | US-86.2 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-approvals(7)`](../../manual/sb-approvals.7.md) |
| Laws | LAW-14, LAW-35, LAW-46 (proposed) |
| Depends on | SB-8601, SB-4806, SB-8001, SB-7401, SB-8305 |
| Status | Done |

## Why

A reorg, procedure change, grant or staffing batch is decided without seeing what it would change.

## Acceptance criteria

- [x] The last 30 days are replayed through the changed staff, sealed
- [x] The proposal gets what would differ: routing, who'd be asked, promises, acts held and cost
- [x] Required for a reorg and a staffing batch, optional for the rest

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Replay
- [x] Evidence on proposals
- [x] Required where decided
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [32-team-customers-drills.md](../../docs/32-team-customers-drills.md#the-twenty-features).

2026-12-02: built. `ReplayOn` (pure), `Replay` at `POST /v1/spaces/NAME/replay`, `Hire.Replay` attached by `ProposeBatch` and required by `DecideBatch`, `ReplayMove` in `GET /v1/admin/tree/plan` (`Admin.Replay`). Grants and procedure changes replay as the agent no longer waiting for a tap. Tested in TestDrillTheCompanyThroughARunningCell and LAW-46.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
