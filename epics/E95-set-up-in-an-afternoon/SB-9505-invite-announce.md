---
title: "SB-9505: Invite people and announce it"
summary: "Every company writes its own launch emails and kickoff from scratch, and some never do."
---

# SB-9505: Invite people and announce it

| Field | Value |
|---|---|
| Epic | [E95 Set Up in an Afternoon](README.md) |
| Wave / slice | W94 / S94.2 |
| Stories | US-95.2 |
| Manual | [`sb-onboarding(7)`](../../manual/sb-onboarding.7.md), [`sb-admin(3)`](../../manual/sb-admin.3.md) |
| Laws | LAW-09, LAW-12 |
| Depends on | SB-2307, SB-2101, SB-9403 |
| Status | Open |

## Why

Every company writes its own launch emails and kickoff from scratch, and some never do.

## Acceptance criteria

- [ ] Pilot invitation, company launch and office-hours templates, previewed with the company's spaces and starters
- [ ] Sent by email or DM to a SCIM group only with `confirm` carrying the count shown; each person gets each template once
- [ ] A kickoff kit in sb-onboarding(7)

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] The templates and preview
- [ ] `POST /v1/admin/announce` with confirm and once-only
- [ ] The kickoff kit
- [ ] API tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-03: proposed. The full description is in [35-learn-setup-sturdy.md](../../docs/35-learn-setup-sturdy.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
