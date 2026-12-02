---
title: "SB-8703: A person one click away"
summary: "A customer helped by a machine must never be stuck with it."
---

# SB-8703: A person one click away

| Field | Value |
|---|---|
| Epic | [E87 Serve Customers Directly](README.md) |
| Wave / slice | W86 / S86.1 |
| Stories | US-87.1 |
| Manual | [`sb-api(3)`](../../manual/sb-api.3.md), [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-14, LAW-38, LAW-45, LAW-47 (proposed) |
| Depends on | SB-8701, SB-7604, SB-8404, SB-8504 |
| Status | Open |

## Why

A customer helped by a machine must never be stuck with it.

## Acceptance criteria

- [ ] Every answer offers Talk to a person; it's offered first when nothing cleared covers the question, the customer asks twice, anger or a legal word is found, or the account has a renewal warning
- [ ] The handover makes a ticket (or a support queue item) with the conversation and a cited case summary, internal lines marked
- [ ] The role's promise starts and the customer is told its time

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Handover triggers (code's word list, then the small tier)
- [ ] Case summary with marked internal lines
- [ ] Ticket or queue item, and the promise
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
