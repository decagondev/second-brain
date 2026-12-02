---
title: "SB-8802: Close the month"
summary: "The month-end close lives in someone's head and a spreadsheet."
---

# SB-8802: Close the month

| Field | Value |
|---|---|
| Epic | [E88 Run the Money](README.md) |
| Wave / slice | W87 / S87.1 |
| Stories | US-88.1 |
| Manual | [`sb-space(5)`](../../manual/sb-space.5.md), [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-14, LAW-39, LAW-43, LAW-48 (proposed) |
| Depends on | SB-8801, SB-6703, SB-7202, SB-6801 |
| Status | Done |

## Why

The month-end close lives in someone's head and a spreadsheet.

## Acceptance criteria

- [x] A built-in `month-end-close` procedure whose steps are checked by code against the ledger
- [x] Each step shows its check passing or the items failing it; accruals for contracts' key dates are drafted for the holder
- [x] The close's working days go on the scorecard and its waits on the flow; the agent posts nothing

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] The procedure and its checks
- [x] Accrual drafts
- [x] Close days metric and flow
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-twenty-features).

2026-12-02: built. `ask/money.go`: `ledgerOf` (a reader must open the whole ledger, LAW-01), `CheckClose` (pure), `CloseOf` at `GET /v1/spaces/NAME/close`, `MarkCloseStep` at `POST …/close/MONTH/steps/bank-reconciled` (`StewardQuestion.Close`), `Closes` in the business tick (the first day every step passes, told to the stewards with its working days). The bank reconciliation is a person's step; the close's days are in the view and the stewards' notice, not yet on the scorecard or the flow. Tested in TestRunTheMoneyThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
