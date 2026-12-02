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
| Status | Open |

## Why

Asking to buy something means asking three people what the budget, contract and approver are.

## Acceptance criteria

- [ ] Anyone asks to spend through the front door
- [ ] Code finds budget left, the vendor and contract, what's already paid for in the category and who decides at that amount
- [ ] A cited proposal goes to the named decider; the decision reaches the asker, and the purchase stays with them

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Spend request on the front door
- [ ] Evidence by code
- [ ] Proposal and decision back to the asker
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
