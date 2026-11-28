---
title: "SB-6704: Procedures on a schedule"
summary: "A month-end close or quarterly review only happens if someone remembers to start it."
---

# SB-6704: Procedures on a schedule

| Field | Value |
|---|---|
| Epic | [E67 Who Does What](README.md) |
| Wave / slice | W66 / S66.2 |
| Stories | US-67.2 |
| Manual | [`sb-space(5)`](../../manual/sb-space.5.md) |
| Laws | LAW-29 |
| Depends on | SB-6703, SB-4801, SB-4806 |
| Status | Open |

## Why

A month-end close or quarterly review only happens if someone remembers to start it.

## Acceptance criteria

- [ ] A rhythm step of kind `procedure` names a procedure and a cadence (monthly, quarterly or a date)
- [ ] On its day it offers the steward a run to start; nothing starts until they do
- [ ] The reorg dry run lists scheduled procedures

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] The `procedure` rhythm kind and cadence
- [ ] Offer in the steward queue
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: planned.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
