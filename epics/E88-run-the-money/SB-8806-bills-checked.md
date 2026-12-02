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
| Status | Open |

## Why

Duplicates and overcharges are found after they're paid.

## Acceptance criteria

- [ ] Each open bill matched to its vendor, contract price and dates, and a decided request
- [ ] A duplicate, an overcharge, an unknown vendor or an undecided bill becomes a work item with a promised time
- [ ] Approval and payment stay in the ledger

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Matching by code
- [ ] Flags as work items
- [ ] Matches shown on the bill
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
