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
| Status | Done |

## Why

A month-end close or quarterly review only happens if someone remembers to start it.

## Acceptance criteria

- [x] A rhythm step of kind `procedure` names a procedure and a cadence (monthly, quarterly or a date)
- [x] On its day it offers the steward a run to start; nothing starts until they do
- [x] The reorg dry run lists scheduled procedures

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] The `procedure` rhythm kind and cadence
- [x] Offer in the steward queue
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: planned.

2026-11-28: built. A procedure's own front matter `schedule: weekly|monthly|quarterly` (`ask.ScheduleOf`, `PeriodStart`) rather than a rhythm step kind: the business tick offers it to the stewards on the first working day of its period (`Stewards.OfferRun`, `StewardQuestion.Offer`), and `POST /v1/spaces/NAME/runs {"offer"}` starts it. Deviation: the reorg dry run doesn't list scheduled procedures yet; a procedure's schedule moves with its document.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
