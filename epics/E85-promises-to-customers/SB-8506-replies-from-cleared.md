---
title: "SB-8506: Replies only from what's cleared"
summary: "Customer replies are drafted from everything the agent can read."
---

# SB-8506: Replies only from what's cleared

| Field | Value |
|---|---|
| Epic | [E85 Keep Promises to Customers](README.md) |
| Wave / slice | W84 / S84.2 |
| Stories | US-85.2 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-actions(3)`](../../manual/sb-actions.3.md) |
| Laws | LAW-15, LAW-39, LAW-45 (proposed) |
| Depends on | SB-8505, SB-6505, SB-5907 |
| Status | Done |

## Why

Customer replies are drafted from everything the agent can read.

## Acceptance criteria

- [x] Support and mailbox agents draft replies from cleared knowledge and the customer's own history
- [x] Internal context is shown beside the draft, marked Internal: don't send
- [x] With nothing cleared, the draft says so and asks the role's holder; a person sends and no grant covers a customer reply

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Cleared drafting
- [x] Internal beside
- [x] Gap to the holder
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [32-team-customers-drills.md](../../docs/32-team-customers-drills.md#the-twenty-features).

2026-12-02: built. `AgentDraftFor` splits a customer draft (`customerText`, `## Internal: don't send`, `SavedThread.Customer/NothingCleared`); the support view's and the mailbox's drafts run `WithCustomer`; the web shows the warning on a customer draft. Asking the holder for a cleared answer is the draft's own text and the monthly draft (SB-8507). Tested in TestKeepPromisesToCustomersThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
