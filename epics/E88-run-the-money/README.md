---
title: "E88 Run the Money"
summary: "Finance work runs on the AI staff: the books closed on a checklist code checks, every variance explained with its evidence, cash forecast by arithmetic, spending asked for and decided in one place, bills checked before a person approves them, and no agent ever moving money."
---

# E88: Run the Money

> Finance work runs on the AI staff: the books closed on a checklist code checks, every variance explained with its evidence, cash forecast by arithmetic, spending asked for and decided in one place, bills checked before a person approves them, and no agent ever moving money.

**Waves:** W87 · **Tickets:** 7 · **Stories:** 2

Planned 2026-12-02 after W85, with the user. The concept is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md). Every ticket keeps to the rules there and in earlier waves: no new service the cell must run, no new store, no new third-party Go module (Xero on the standard library, ADR-0027 proposed), the ledger read-only, forecasts by code with their inputs, payroll as department totals only, and no agent moves money.

## User stories

- **US-88.1**: As a *finance holder* or a *finance head*, I want the ledger read, the month closed on checks, every variance explained and cash forecast, so that the books run on evidence. Delivered by SB-8801, SB-8802, SB-8803, SB-8804.
- **US-88.2**: As *anyone who spends*, a *decider* or a *finance holder*, I want to ask to spend in one place, bills checked before approval and a law that no agent moves money, so that money is spent on purpose and only by people. Delivered by SB-8805, SB-8806, SB-8807.

## Slices

| Slice | Name | Delivers | Tickets |
|---|---|---|---|
| S87.1 | The books | The ledger, read, Close the month, Every variance explained, Cash ahead | SB-8801, SB-8802, SB-8803, SB-8804 |
| S87.2 | Spending | Ask to spend, Bills checked before they're approved, No agent moves money, and what each department costs | SB-8805, SB-8806, SB-8807 |

## Exit gate

- [x] The ledger is read from QuickBooks and Xero with no account number in any chunk
- [x] The close's steps are checked by code; each variance over its threshold is explained with cites or says none was found
- [x] No tool declaring `money` can run, be linted in or be granted (LAW-48 green)
- [x] Every law test still green; no new store, service or Go module

## Tickets

| Ticket | Wave / slice | Title | Laws |
|---|---|---|---|
| [SB-8801](SB-8801-ledger-read.md) | W87 / S87.1 | The ledger, read | LAW-03, LAW-07, LAW-09, LAW-19 |
| [SB-8802](SB-8802-close-month.md) | W87 / S87.1 | Close the month | LAW-14, LAW-39, LAW-43, LAW-48 (proposed) |
| [SB-8803](SB-8803-variance-explained.md) | W87 / S87.1 | Every variance explained | LAW-14, LAW-35, LAW-43 |
| [SB-8804](SB-8804-cash-ahead.md) | W87 / S87.1 | Cash ahead | LAW-14, LAW-35, LAW-44 |
| [SB-8805](SB-8805-ask-to-spend.md) | W87 / S87.2 | Ask to spend | LAW-14, LAW-35, LAW-39, LAW-48 (proposed) |
| [SB-8806](SB-8806-bills-checked.md) | W87 / S87.2 | Bills checked before they're approved | LAW-14, LAW-38, LAW-48 (proposed) |
| [SB-8807](SB-8807-no-agent-moves-money.md) | W87 / S87.2 | No agent moves money, and what each department costs | LAW-39, LAW-42, LAW-44, LAW-48 (proposed) |

## Decisions for the user

Approved by the user on 2026-12-02 ([33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#decisions-for-the-user)), every recommended decision.
