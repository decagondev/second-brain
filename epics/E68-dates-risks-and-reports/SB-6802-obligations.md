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
| Status | Open |

## Why

Filings, audits, certifications and licences live in someone's head or calendar.

## Acceptance criteria

- [ ] A document with `type: obligation` (due, recurs, owner) and every confirmed contract date join `GET /v1/spaces/NAME/calendar`, with the next 90 days on the home
- [ ] Owners are reminded 60, 30 and 7 days before, once each, and a recurring one's next date is computed when it's marked done
- [ ] One overdue 5 working days goes up the tree; the calendar downloads as an iCalendar file

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] `ask.ParseObligation` and the calendar
- [ ] Reminders and climbing
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: planned.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
