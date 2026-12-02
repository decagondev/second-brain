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
| Status | Open |

## Why

The staff can't run the money from a chart of accounts and a monthly report.

## Acceptance criteria

- [ ] QuickBooks also reads open bills and invoices, each bank account's last reconciled date and monthly totals by account and class
- [ ] A Xero adapter (ADR-0027 proposed, standard library) reads the same shape against a recorded fake
- [ ] No account, routing or card number, tax id or per-person payroll line is read (LAW-07 law test)

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] ADR-0027
- [ ] QuickBooks reads
- [ ] Xero adapter and its fake
- [ ] LAW-07 test over ledger chunks
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
