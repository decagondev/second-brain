---
title: "SB-8501: Commitments found"
summary: "Nobody tracks what someone at the company promised a customer."
---

# SB-8501: Commitments found

| Field | Value |
|---|---|
| Epic | [E85 Keep Promises to Customers](README.md) |
| Wave / slice | W84 / S84.1 |
| Stories | US-85.1 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-connector(3)`](../../manual/sb-connector.3.md) |
| Laws | LAW-09, LAW-14, LAW-35, LAW-37 |
| Depends on | SB-6504, SB-6206, SB-610, SB-5907, SB-6801 |
| Status | Done |

## Why

Nobody tracks what someone at the company promised a customer.

## Acceptance criteria

- [x] Code finds candidate sentences with a date in tickets, CRM deals, a named mailbox and contracts; the small tier confirms and names account, date and role
- [x] Each is proposed to the owning role's holder with its cite; only confirmed ones are tracked, and a declined one isn't proposed again
- [x] Nothing is read that the holder couldn't open

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Candidate finder
- [x] Small-tier confirm
- [x] Proposal to the holder
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [32-team-customers-drills.md](../../docs/32-team-customers-drills.md#the-twenty-features).

2026-12-02: built. `ask/customers.go`: `FindCommitmentSentences` and `CommitmentDate` (pure), `FindCommitments` in the business tick with the small tier's `commitment` prompt (code's finding stands with no model), the account from the CRM records the document names, the owning role by `wordShare`; `StewardQuestion.Commitment`, `GET /v1/spaces/NAME/commitments`, `POST …/commitments/ID`; web `CommitmentsCard`. A commitment is kept in the space's queue with its role rather than as a work item, since a role with no agent has no work item. Tested in TestKeepPromisesToCustomersThroughARunningCell and web `customers.test.tsx`.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
