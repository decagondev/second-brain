---
title: "SB-8801: The ledger, read"
summary: "The staff can't run the money from a chart of accounts and a monthly report."
---

# SB-8801: The ledger, read

| Field | Value |
|---|---|
| Epic | [E88 Run the Money](README.md) |
| Wave / slice | W87 / S87.1 |
| Stories | US-88.1 |
| Manual | [`sb-connector(3)`](../../manual/sb-connector.3.md), [`sb-cell(5)`](../../manual/sb-cell.5.md) |
| Laws | LAW-03, LAW-07, LAW-09, LAW-19 |
| Depends on | SB-1105 |
| Status | In review |

## Why

The staff can't run the money from a chart of accounts and a monthly report.

## Acceptance criteria

- [x] QuickBooks also reads open bills and invoices, each bank account's last reconciled date and monthly totals by account and class
- [x] A Xero adapter (ADR-0027 proposed, standard library) reads the same shape against a recorded fake
- [x] No account, routing or card number, tax id or per-person payroll line is read (LAW-07 law test)

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] ADR-0027
- [x] QuickBooks reads
- [x] Xero adapter and its fake
- [x] LAW-07 test over ledger chunks
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-twenty-features).

2026-12-02: built. QuickBooks reads bills and invoices dated in its 13 months (was 12) and `books` (the preferences' close date); `internal/adapters/connectors/xero` (ADR-0027) reads accounts, budgets, bills (`ACCPAY`), invoices (`ACCREC`), the monthly profit and loss and the period lock date, standard library only; package `ledger` writes both alike. Tested against `qbotest` and `xerotest` (TestBillsInvoicesAndTheBooks, TestTheLedgerRead, the contract kit). Reconciliation status isn't in either API, so the close's bank step is a person's (SB-8802); spend by class comes from bills' class, not a class report. In review until a real QuickBooks sandbox company and a Xero demo company pass `sb prove`.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
