---
title: "SB-6803: A vendor register"
summary: "Nobody can say who owns a tool, what it costs or when its contract ends."
---

# SB-6803: A vendor register

| Field | Value |
|---|---|
| Epic | [E68 Dates, Risks and Reports](README.md) |
| Wave / slice | W67 / S67.1 |
| Stories | US-68.1 |
| Manual | [`sb-api(3)`](../../manual/sb-api.3.md), [`sb-departments(7)`](../../manual/sb-departments.7.md) |
| Laws | LAW-01, LAW-14 |
| Depends on | SB-6801, SB-1105 |
| Status | Done |

## Why

Nobody can say who owns a tool, what it costs or when its contract ends.

## Acceptance criteria

- [x] A document with `type: vendor` (owner, annual cost, contract, data held, label) becomes a vendor
- [x] `GET /v1/spaces/NAME/vendors` shows each with its owner, contract dates and 12 months of QuickBooks spend computed by code
- [x] A vendor holding personal data with no contract is flagged to its owner

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] `ask.ParseVendor` and the register
- [x] Spend from QuickBooks
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: planned.

2026-11-28: built. `ask.ParseVendor`, `Stewards.VendorsOf`, `GET /v1/spaces/NAME/vendors`: owner, cost, the contract's confirmed dates for someone who can open it, and 12 months of the profit and loss lines naming the vendor summed by code; a vendor with personal data and no contract is flagged and its owner told once; web `VendorsCard`.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
