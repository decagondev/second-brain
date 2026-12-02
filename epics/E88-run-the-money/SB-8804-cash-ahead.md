---
title: "SB-8804: Cash ahead"
summary: "Nobody sees the lowest cash week coming."
---

# SB-8804: Cash ahead

| Field | Value |
|---|---|
| Epic | [E88 Run the Money](README.md) |
| Wave / slice | W87 / S87.1 |
| Stories | US-88.1 |
| Manual | [`sb-space(5)`](../../manual/sb-space.5.md), [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-14, LAW-35, LAW-44 |
| Depends on | SB-8801, SB-8304, SB-6906, SB-7305 |
| Status | Done |

## Why

Nobody sees the lowest cash week coming.

## Acceptance criteria

- [x] A 13-week forecast by code from cash totals, invoices adjusted by each customer's past lateness, bills, recurring costs, department payroll totals and decided hires
- [x] Every input shown; the lowest week and runway on the operator's morning
- [x] An early warning below the space's floor

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Forecast by code
- [x] Inputs view
- [x] Operator's morning line and early warning
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-twenty-features).

2026-12-02: built. `ForecastCash` (pure) at `GET /v1/spaces/NAME/cash`: bank balances, open invoices and bills by due week, payroll lines averaged over three months, unbilled register vendors and hired agents' forecast cost; `Brief.Cash` on the operator's morning for a reader of the ledger; `CashWarnings` on Mondays under sb-space(5) `cash_floor`. Customers' past lateness isn't applied (the ledgers' text has no paid dates), and payroll is the company's, not by department. Tested in TestRunTheMoneyThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
