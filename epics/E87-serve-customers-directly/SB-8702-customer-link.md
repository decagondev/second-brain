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
| Status | Done |

## Why

A customer can't see their own requests or what the company promised them without asking a person.

## Acceptance criteria

- [x] A person adds a signed link (one account, 7 days, revocable) to a reply
- [x] Behind it the customer sees that account's open tickets, promised times and commitments marked Tell the customer, and nothing of any other account
- [x] Questions there draw only on cleared knowledge and that account's own tickets and mail; an expired or revoked link shows the plain page

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Signed links: issue, check, revoke
- [x] Tell the customer on a commitment
- [x] The customer's requests view
- [x] Audit of each opening
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-twenty-features).

2026-12-02: built. `NewCustomerLink` at `POST /v1/spaces/NAME/customer-links` (HMAC under `state/help/link.key`, made on first use), `RevokeCustomerLink`, `openLink` (audited as `customer-link:ID`), `HelpRequestsOf` at `GET /v1/help/requests?k=`, `Commitment.Tell` from a decision's `tell`; the account's own tickets may be cited behind the link. Web: Confirm and tell the customer, and Give the customer a link on the account. Tested in TestServeCustomersDirectlyThroughARunningCell and web `customers.test.tsx`.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
