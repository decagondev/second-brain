---
title: "SB-7507: Workload"
summary: "An agent takes every item at once, and nobody notices when its queue falls behind."
---

# SB-7507: Workload

| Field | Value |
|---|---|
| Epic | [E75 An Agent for Every Job](README.md) |
| Wave / slice | W74 / S74.3 |
| Stories | US-75.3 |
| Manual | [`sb-space(5)`](../../manual/sb-space.5.md), [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-observability(7)`](../../manual/sb-observability.7.md) |
| Laws | LAW-10, LAW-35 |
| Depends on | SB-7204, SB-7306 |
| Status | Open |

## Why

An agent takes every item at once, and nobody notices when its queue falls behind.

## Acceptance criteria

- [ ] Each head and job agent works at most `max_working` items at once (default 5) and queues the rest
- [ ] The control room shows each agent's queue, working items, oldest item and average wait
- [ ] An overdue queue tells the holder and owner once with options, and nothing is reassigned by itself

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] sb-space(5) `max_working`
- [ ] Queueing in the work sweep
- [ ] Control room workload section
- [ ] Overdue notice with its three options
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [29-jobs-reach-run.md](../../docs/29-jobs-reach-run.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
