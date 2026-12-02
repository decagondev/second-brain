---
title: "SB-8805: Ask to spend"
summary: "Asking to buy something means asking three people what the budget, contract and approver are."
---

# SB-8805: Ask to spend

| Field | Value |
|---|---|
| Epic | [E88 Run the Money](README.md) |
| Wave / slice | W87 / S87.2 |
| Stories | US-88.2 |
| Manual | [`sb-api(3)`](../../manual/sb-api.3.md), [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-14, LAW-35, LAW-39, LAW-48 (proposed) |
| Depends on | SB-7905, SB-6803, SB-7001, SB-7002 |
| Status | Done |

## Why

Asking to buy something means asking three people what the budget, contract and approver are.

## Acceptance criteria

- [x] Anyone asks to spend through the front door
- [x] Code finds budget left, the vendor and contract, what's already paid for in the category and who decides at that amount
- [x] A cited proposal goes to the named decider; the decision reaches the asker, and the purchase stays with them

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Spend request on the front door
- [x] Evidence by code
- [x] Proposal and decision back to the asker
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-twenty-features).

2026-12-02: built. `AskToSpend` at `POST /v1/spaces/NAME/spend` (`StewardQuestion.Spend`: budget, spend and what is left this month for a ledger reader, the vendor and its contract, vendors already paid, the decision-rights row for purchases), `DecideSpend` at `POST …/spend/ID` by that decider. It is its own request rather than a front-door request or a proposal document. Tested in TestRunTheMoneyThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
