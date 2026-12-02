---
title: "SB-8702: A customer's own requests"
summary: "A customer can't see their own requests or what the company promised them without asking a person."
---

# SB-8702: A customer's own requests

| Field | Value |
|---|---|
| Epic | [E87 Serve Customers Directly](README.md) |
| Wave / slice | W86 / S86.1 |
| Stories | US-87.1 |
| Manual | [`sb-api(3)`](../../manual/sb-api.3.md), [`sb-space(5)`](../../manual/sb-space.5.md) |
| Laws | LAW-07, LAW-14, LAW-35, LAW-45, LAW-47 (proposed) |
| Depends on | SB-8701, SB-8404, SB-8501 |
| Status | Open |

## Why

A customer can't see their own requests or what the company promised them without asking a person.

## Acceptance criteria

- [ ] A person adds a signed link (one account, 7 days, revocable) to a reply
- [ ] Behind it the customer sees that account's open tickets, promised times and commitments marked Tell the customer, and nothing of any other account
- [ ] Questions there draw only on cleared knowledge and that account's own tickets and mail; an expired or revoked link shows the plain page

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Signed links: issue, check, revoke
- [ ] Tell the customer on a commitment
- [ ] The customer's requests view
- [ ] Audit of each opening
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
