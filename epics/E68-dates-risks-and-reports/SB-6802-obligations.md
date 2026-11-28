---
title: "SB-6802: An obligations calendar"
summary: "Filings, audits, certifications and licences live in someone's head or calendar."
---

# SB-6802: An obligations calendar

| Field | Value |
|---|---|
| Epic | [E68 Dates, Risks and Reports](README.md) |
| Wave / slice | W67 / S67.1 |
| Stories | US-68.1 |
| Manual | [`sb-api(3)`](../../manual/sb-api.3.md), [`sb-departments(7)`](../../manual/sb-departments.7.md) |
| Laws | LAW-01, LAW-15 |
| Depends on | SB-6801, SB-6702, SB-4104 |
| Status | Done |

## Why

Filings, audits, certifications and licences live in someone's head or calendar.

## Acceptance criteria

- [x] A document with `type: obligation` (due, recurs, owner) and every confirmed contract date join `GET /v1/spaces/NAME/calendar`, with the next 90 days on the home
- [x] Owners are reminded 60, 30 and 7 days before, once each, and a recurring one's next date is computed when it's marked done
- [x] One overdue 5 working days goes up the tree; the calendar downloads as an iCalendar file

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] `ask.ParseObligation` and the calendar
- [x] Reminders and climbing
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: planned.

2026-11-28: built. `ask.ParseObligation`, `NextDue`, `Stewards.CalendarOf`, `Reminders` (60, 30 and 7 days, once each, to the owner, a role's holder, or the stewards), overdue 5 working days to the parent's stewards; `GET /v1/spaces/NAME/calendar` (`?format=ics`), `POST /v1/spaces/NAME/calendar/done` with done dates under `state/business/done-spc_NAME.json`; notify kind `due`; web `CalendarCard`.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
