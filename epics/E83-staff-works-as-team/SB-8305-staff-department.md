---
title: "SB-8305: Staff a new department"
summary: "A new department's agents are proposed and decided one at a time."
---

# SB-8305: Staff a new department

| Field | Value |
|---|---|
| Epic | [E83 The Staff Works as a Team](README.md) |
| Wave / slice | W82 / S82.2 |
| Stories | US-83.2 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-departments(7)`](../../manual/sb-departments.7.md) |
| Laws | LAW-37, LAW-39 |
| Depends on | SB-7106, SB-7501, SB-7504 |
| Status | Done |

## Why

A new department's agents are proposed and decided one at a time.

## Acceptance criteria

- [x] A department template's roles and job agents are proposed together and decided once
- [x] Each agent still gets its own pack, check and probation
- [x] One that fails its check is left out without holding the rest

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Bulk proposal
- [x] Per-agent checks
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: proposed. The full description is in [31-close-prove-team.md](../../docs/31-close-prove-team.md#the-twenty-features).

2026-12-01: built. `ask.BatchRequest`, `ProposeBatch`, `DecideBatch`, `Hire.Batch`, `errorsIsAny`; `POST /v1/spaces/NAME/hires/batch`, `POST /v1/spaces/NAME/hires/batch/ID/decide`. Proposed from any roles the steward names, not yet from a department template. Tested in TestTheStaffWorksAsATeamThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
