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
| Status | Open |

## Why

Operators see agents one by one, not the work they're doing across the company.

## Acceptance criteria

- [ ] `GET /v1/admin/work` and a section of the Agents page show every item by department and state, waits with their ages, cost and rules blocked
- [ ] Minutes saved is computed from accepted unedited items and the procedure's `minutes:`, with its method shown
- [ ] Pause on each head stops it within 10 seconds

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] `GET /v1/admin/work`
- [ ] Web section on the Agents page
- [ ] Minutes saved with method
- [ ] Tests
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned. The full description is in [28-book-orchestrate-act.md](../../docs/28-book-orchestrate-act.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
