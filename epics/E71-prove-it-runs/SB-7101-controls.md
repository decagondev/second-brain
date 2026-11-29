---
title: "SB-7101: Controls"
summary: "Procedures run and policies are read, but none of it is tied to a control an auditor asks about."
---

# SB-7101: Controls

| Field | Value |
|---|---|
| Epic | [E71 Prove It Runs](README.md) |
| Wave / slice | W70 / S70.1 |
| Stories | US-71.1 |
| Manual | [`sb-departments(7)`](../../manual/sb-departments.7.md), [`sb-api(3)`](../../manual/sb-api.3.md) |
| Laws | LAW-14, LAW-15 |
| Depends on | SB-6703, SB-4103, SB-3504 |
| Status | Done |

## Why

Procedures run and policies are read, but none of it is tied to a control an auditor asks about.

## Acceptance criteria

- [x] A document with `type: control` names its owner role, period, frameworks and evidence
- [x] Each period code computes met, missing or partial from the brain's own records
- [x] The owner sees why one is missing

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] `ask.ParseControl`
- [x] Status per period
- [x] `GET /v1/spaces/NAME/controls`
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned.

2026-11-29: built. `ask.ParseControl` (`procedure:`, `policy:…>=N`, `access_review`, `review:`), `ControlPeriod`, `Stewards.controlStatus` from runs (`ActionsIn`), policy reads (`policyStatuses`), people reviews (`Stewards.AccessReviews`, `Cell.accessReviews`) and review marks, `Stewards.Controls`, `GET /v1/spaces/NAME/controls`; web `Prove.tsx` `ControlsCard`. Tested in TestParseControlAndPeriods and TestProveItRunsThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
