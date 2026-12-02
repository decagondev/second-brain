---
title: "SB-8705: Replies sent under a grant"
summary: "A support agent that answers the same cleared question correctly a hundred times still waits for a tap."
---

# SB-8705: Replies sent under a grant

| Field | Value |
|---|---|
| Epic | [E87 Serve Customers Directly](README.md) |
| Wave / slice | W86 / S86.2 |
| Stories | US-87.2 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-approvals(7)`](../../manual/sb-approvals.7.md), [`sb-laws(7)`](../../manual/sb-laws.7.md) |
| Laws | LAW-14, LAW-15, LAW-39, LAW-40, LAW-45, LAW-47 (proposed) |
| Depends on | SB-7401, SB-7602, SB-7404, SB-6505, SB-8506 |
| Status | Done |

## Why

A support agent that answers the same cleared question correctly a hundred times still waits for a tap.

## Acceptance criteria

- [x] A decider signs a grant for the support agent scoped by topic, account, daily volume and hours
- [x] Before sending, code checks every cite is cleared or the customer's own, the rules and second check pass, no handover trigger fired and no person replied in 24 hours
- [x] Probation taps every reply for 14 days, then 1 in 10 is sampled; LAW-47 law test over every customer-facing path

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Grant scope for customer replies
- [x] Pre-send checks
- [x] Probation and sampling
- [x] LAW-47 law test
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-twenty-features).

2026-12-02: built. `ask/customerreply.go`: `GrantLimits.Customer` (`CustomerLimits`), `grantableFor`, `Grant.Covers` for topic and hours, `SignGrant` (audience `customers`, probation at least 14 days), `CustomerReplyGoes` (pure, LAW-47) used by `ProposeAct` for `support-reply`, `ReplyToCustomer` from `Cell.runDraft` when the support head takes a support-view draft, `sampleReply` after one in `sample_every` ran. A reply citing anything not cleared is refused outright. "No person replied in a day" counts replies tapped through the cell. Tested in TestActWhereverTheWorkIsThroughARunningCell and LAW-47.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
