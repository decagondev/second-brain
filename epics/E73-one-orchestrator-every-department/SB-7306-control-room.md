---
title: "SB-7306: The control room"
summary: "Operators see agents one by one, not the work they're doing across the company."
---

# SB-7306: The control room

| Field | Value |
|---|---|
| Epic | [E73 One Orchestrator, Every Department](README.md) |
| Wave / slice | W72 / S72.2 |
| Stories | US-73.2 |
| Manual | [`sb-admin(3)`](../../manual/sb-admin.3.md), [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-10, LAW-35 |
| Depends on | SB-7204, SB-4702 |
| Status | Done |

## Why

Operators see agents one by one, not the work they're doing across the company.

## Acceptance criteria

- [x] `GET /v1/admin/work` and a section of the Agents page show every item by department and state, waits with their ages, cost and rules blocked
- [x] Minutes saved is computed from accepted unedited items and the procedure's `minutes:`, with its method shown
- [x] Pause on each head stops it within 10 seconds

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] `GET /v1/admin/work`
- [x] Web section on the Agents page
- [x] Minutes saved with method
- [x] Tests
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned. The full description is in [28-book-orchestrate-act.md](../../docs/28-book-orchestrate-act.md#the-twenty-features).

2026-11-29: built. `Legwork.ControlRoom` at `GET /v1/admin/work` (heads by state and cost, waiting questions by age, rules blocked by rule, chains, minutes saved from a procedure's `minutes:` with `MinutesMethod`), `WhyHeadPaused` so a paused head's items wait queued, web `ControlRoom` on the console with **Pause**. Tested in TestOneOrchestratorThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
