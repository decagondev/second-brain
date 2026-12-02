---
title: "SB-8906: Hire a person well"
summary: "A hiring manager starts every interview plan from a blank page."
---

# SB-8906: Hire a person well

| Field | Value |
|---|---|
| Epic | [E89 One Workforce](README.md) |
| Wave / slice | W88 / S88.2 |
| Stories | US-89.2 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-14, LAW-29, LAW-32, LAW-44 |
| Depends on | SB-8904, SB-1904 |
| Status | Done |

## Why

A hiring manager starts every interview plan from a blank page.

## Acceptance criteria

- [x] A decided people requisition gets a drafted kit: a job description from the role's duties, questions tied to each duty and a work sample from a real procedure
- [x] Confidential and personal data are left out of the sample
- [x] No candidate data is read, stored or scored

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Kit drafter
- [x] Work sample with data left out
- [x] Law test: no candidate data
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-twenty-features).

2026-12-02: built. `DraftHiringKit` at `POST /v1/spaces/NAME/roles/ROLE/hiring-kit` (a steward or a holder of the role it reports to): description, duties, two questions a duty, a work sample from a procedure that is neither confidential nor restricted nor personal, emails and numbers masked. Drafted by code, on request rather than when a requisition is decided. Tested in TestOneWorkforceThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
