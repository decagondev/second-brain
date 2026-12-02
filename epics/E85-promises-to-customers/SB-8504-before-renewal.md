---
title: "SB-8504: Before a renewal"
summary: "A renewal arrives without anyone looking at the account first."
---

# SB-8504: Before a renewal

| Field | Value |
|---|---|
| Epic | [E85 Keep Promises to Customers](README.md) |
| Wave / slice | W84 / S84.1 |
| Stories | US-85.1 |
| Manual | [`sb-space(5)`](../../manual/sb-space.5.md), [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-14, LAW-29, LAW-35 |
| Depends on | SB-8503, SB-6801, SB-6906, SB-6804 |
| Status | Done |

## Why

A renewal arrives without anyone looking at the account first.

## Acceptance criteria

- [x] `renewal_days` (90) before a renewal key date, the owning role gets a cited draft brief
- [x] Code raises an early warning on two missed commitments in a quarter, doubled tickets or 45 days without contact

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Renewal brief
- [x] Early warnings
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [32-team-customers-drills.md](../../docs/32-team-customers-drills.md#the-twenty-features).

2026-12-02: built. sb-space(5) `renewal_days` (`manifest.Space.RenewalDays`), `Renewals` in the business tick (`renewalBrief`, thread kind `renewal`, `accountWarnings`: two missed commitments in 90 days or 45 days without contact). Ticket volume doubling is left out: tickets carry no reliable opening date across vendors. Tested in TestKeepPromisesToCustomersThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
