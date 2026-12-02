---
title: "ADR-0027: Xero is read through an adapter built with the standard library, read-only, writing the same ledger text as QuickBooks"
summary: "Xero, beside QuickBooks Online, read-only over its accounting API with no new Go module: accounts, budgets, bills, invoices, the monthly profit and loss and the period lock date, written as every ledger adapter writes them, so the finance views read either ledger alike. Bank and tax numbers, contacts' details and payroll are never read. No agent moves money (LAW-48)."
---

# ADR-0027: Xero is read through an adapter built with the standard library, read-only, writing the same ledger text as QuickBooks

| Status | Date | Deciders |
|---|---|---|
| Accepted (plan, W87) | 2026-12-02 | Platform lead (the user) |

## Context

W87 runs the money on the AI staff: the month's close, variances, cash ahead, spend requests and bills checked before approval ([33-customers-money-workforce.md](../33-customers-money-workforce.md)). The cell reads QuickBooks Online (SB-1105). Many smaller companies, in the UK and elsewhere, keep their books in Xero instead.

## Decision

- **One adapter, standard library only.** OAuth 2 bearer token and the organisation's tenant id at `vault://tenants/TENANT/connectors/accounting`, JSON over HTTPS, `If-Modified-Since` for changes. No SDK and no new Go module (ADR-0017's allow-list doesn't change).
- **Read-only.** Accounts, budgets, bills (`ACCPAY`) and invoices (`ACCREC`) dated in the last 13 months, the monthly profit and loss and the organisation's period lock date. Nothing is written; the adapter's `Act` is `ENOTSUP`.
- **The same text as QuickBooks.** Bills, invoices and the books' date are written by package `ledger` for both adapters, so the finance views (SB-8802 to SB-8807) don't know which ledger they read.
- **Never read:** bank account numbers, tax numbers, a contact's address, email or phone, and payroll. They aren't declared and are dropped if Xero sends them.
- **Readers are listed by the tenant,** as for QuickBooks: Xero's API doesn't say who may see its reports.
- **Recorded fake first.** Built against `xerotest`; a real run stays In review until `sb prove` passes on a Xero demo company.

## Alternatives rejected

- **QuickBooks only.** Leaves out companies on Xero, a common ledger for the companies the platform serves.
- **A ledger write tool (posting journals, approving bills).** Money stays with a person in the ledger (LAW-48).
