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
| Status | Open |

## Why

A support agent that answers the same cleared question correctly a hundred times still waits for a tap.

## Acceptance criteria

- [ ] A decider signs a grant for the support agent scoped by topic, account, daily volume and hours
- [ ] Before sending, code checks every cite is cleared or the customer's own, the rules and second check pass, no handover trigger fired and no person replied in 24 hours
- [ ] Probation taps every reply for 14 days, then 1 in 10 is sampled; LAW-47 law test over every customer-facing path

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Grant scope for customer replies
- [ ] Pre-send checks
- [ ] Probation and sampling
- [ ] LAW-47 law test
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
