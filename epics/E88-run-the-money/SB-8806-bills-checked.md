---
title: "SB-8806: Bills checked before they're approved"
summary: "Duplicates and overcharges are found after they're paid."
---

# SB-8806: Bills checked before they're approved

| Field | Value |
|---|---|
| Epic | [E88 Run the Money](README.md) |
| Wave / slice | W87 / S87.2 |
| Stories | US-88.2 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-14, LAW-38, LAW-48 (proposed) |
| Depends on | SB-8801, SB-6803, SB-8805, SB-8404 |
| Status | Done |

## Why

Duplicates and overcharges are found after they're paid.

## Acceptance criteria

- [x] Each open bill matched to its vendor, contract price and dates, and a decided request
- [x] A duplicate, an overcharge, an unknown vendor or an undecided bill becomes a work item with a promised time
- [x] Approval and payment stay in the ledger

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Matching by code
- [x] Flags as work items
- [x] Matches shown on the bill
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-twenty-features).

2026-12-02: built. `CheckBills` (pure: a likely duplicate within 7 days, more than the vendor's annual cost, a vendor off the register that no agreed request names) and `Bills` in the business tick (`StewardQuestion.BillFlag` once per bill for the bills role, on its promise, holders told a count). The register holds an annual cost, not a contract price per bill, so overcharges are checked against the year. Tested in TestRunTheMoneyThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
