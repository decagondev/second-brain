---
title: "E90 Make It Solid"
summary: "Before more features, the platform is solid again: no flaky test, the new surfaces reviewed and threat-modelled, every job safe to crash, the narrowings of recent waves finished, the write tools one command from real vendors, fast at a company's size, and the manual and coverage honest."
---

# E90: Make It Solid

> Before more features, the platform is solid again: no flaky test, the new surfaces reviewed and threat-modelled, every job safe to crash, the narrowings of recent waves finished, the write tools one command from real vendors, fast at a company's size, and the manual and coverage honest.

**Waves:** W89 · **Tickets:** 7 · **Stories:** 1

Planned 2026-12-02 after W85, with the user. The concept is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md). Every ticket keeps to the rules there and in earlier waves: no behaviour change beyond the fixes and the narrowings named on each ticket, no new store, service or Go module, and flakes fixed rather than retried or quarantined.

## User stories

- **US-90.1**: As the *platform owner*, I want the platform made solid before more features, so that what companies run is as reliable, safe and fast as its laws say. Delivered by SB-9001, SB-9002, SB-9003, SB-9004, SB-9005, SB-9006, SB-9007.

## Slices

| Slice | Name | Delivers | Tickets |
|---|---|---|---|
| S89.1 | Solid | No flaky tests, Fresh eyes on W71 to W88, Safe to crash | SB-9001, SB-9002, SB-9003 |
| S89.2 | Finished | What W83 to W85 narrowed, finished, Write tools ready for real vendors | SB-9004, SB-9005 |
| S89.3 | Fast and honest | Fast at a company's size, The manual and the code agree again | SB-9006, SB-9007 |

## Exit gate

- [ ] Twenty shuffled race runs of the cell and law suites green; no test reads the wall clock unmarked
- [ ] No open critical or high finding; the threat model covers every surface added since W71
- [ ] Every scheduled job passes the crash test; the narrowings of W83 to W85 are closed
- [ ] Budgets met at the scale fixture and enforced in CI; the manual check and the coverage floor green

## Tickets

| Ticket | Wave / slice | Title | Laws |
|---|---|---|---|
| [SB-9001](SB-9001-no-flaky-tests.md) | W89 / S89.1 | No flaky tests | LAW-05, LAW-11 |
| [SB-9002](SB-9002-fresh-eyes-w71-w88.md) | W89 / S89.1 | Fresh eyes on W71 to W88 | LAW-03, LAW-07, LAW-09, LAW-45, LAW-47 (proposed), LAW-48 (proposed) |
| [SB-9003](SB-9003-safe-to-crash.md) | W89 / S89.1 | Safe to crash | LAW-04, LAW-05, LAW-11 |
| [SB-9004](SB-9004-narrowings-finished.md) | W89 / S89.2 | What W83 to W85 narrowed, finished | LAW-14, LAW-35, LAW-44, LAW-46 |
| [SB-9005](SB-9005-write-tools-ready.md) | W89 / S89.2 | Write tools ready for real vendors | LAW-39, LAW-42 |
| [SB-9006](SB-9006-fast-at-size.md) | W89 / S89.3 | Fast at a company's size | none changed |
| [SB-9007](SB-9007-manual-agrees-again.md) | W89 / S89.3 | The manual and the code agree again | LAW-16 |

## Decisions for the user

Approved by the user on 2026-12-02 ([33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#decisions-for-the-user)), every recommended decision.
