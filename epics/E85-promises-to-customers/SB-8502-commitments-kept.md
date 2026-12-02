---
title: "SB-8502: Commitments kept"
summary: "A promise to a customer has no clock and no one is told as it runs late."
---

# SB-8502: Commitments kept

| Field | Value |
|---|---|
| Epic | [E85 Keep Promises to Customers](README.md) |
| Wave / slice | W84 / S84.1 |
| Stories | US-85.1 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-14, LAW-35, LAW-38, LAW-44 (proposed) |
| Depends on | SB-8501, SB-7204, SB-8302 |
| Status | Done |

## Why

A promise to a customer has no clock and no one is told as it runs late.

## Acceptance criteria

- [x] A confirmed commitment is a work item with its date, nudged at 75% and climbing when missed, never reassigned
- [x] It's marked kept with evidence or missed, by code
- [x] The monthly review shows each role's commitments kept

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Work item and clock
- [x] Kept or missed
- [x] Review line
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [32-team-customers-drills.md](../../docs/32-team-customers-drills.md#the-twenty-features).

2026-12-02: built. `Commitments` in the business tick (kept when its ticket's Status says closed, missed once past due and told to the role above, nudged at 75%), `CommitmentLines` on `GET /v1/spaces/NAME/promises`. Tested in TestKeepPromisesToCustomersThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
