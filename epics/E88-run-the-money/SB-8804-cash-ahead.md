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
| Status | Open |

## Why

Nobody sees the lowest cash week coming.

## Acceptance criteria

- [ ] A 13-week forecast by code from cash totals, invoices adjusted by each customer's past lateness, bills, recurring costs, department payroll totals and decided hires
- [ ] Every input shown; the lowest week and runway on the operator's morning
- [ ] An early warning below the space's floor

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Forecast by code
- [ ] Inputs view
- [ ] Operator's morning line and early warning
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
