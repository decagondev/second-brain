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
| Status | Done |

## Why

Every company writes its own launch emails and kickoff from scratch, and some never do.

## Acceptance criteria

- [x] Pilot invitation, company launch and office-hours templates, previewed with the company's spaces and starters
- [x] Sent by email or DM to a SCIM group only with `confirm` carrying the count shown; each person gets each template once
- [x] A kickoff kit in sb-onboarding(7)

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] The templates and preview
- [x] `POST /v1/admin/announce` with confirm and once-only
- [x] The kickoff kit
- [x] API tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-03: proposed. The full description is in [35-learn-setup-sturdy.md](../../docs/35-learn-setup-sturdy.md#the-twenty-features).

2026-12-03: built. `internal/core/announce` (pilot-invite, launch, office-hours, filled with the company, the group's spaces and their starters); `GET /v1/admin/announcements[/NAME?group=G]`, `POST /v1/admin/announcements/NAME/send` with `confirm` (named per announcement rather than `/v1/admin/announce`), once per person in `state/setup/announced.json`, one audit row with the count, notify kind `announce`; the kickoff kit in sb-onboarding(7). The preview screen comes with the console after the restyle.

2026-12-06: the console card built too: `Announcements` previews to a group and sends with the count just read. `setup.test.tsx`.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
