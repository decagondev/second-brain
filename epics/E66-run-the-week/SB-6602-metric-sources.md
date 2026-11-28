---
title: "SB-6602: Numbers from where they live"
summary: "The numbers a team runs on already sit in sheets, QuickBooks, HubSpot, trackers and the brain's own counts, and nothing reads them as a measure."
---

# SB-6602: Numbers from where they live

| Field | Value |
|---|---|
| Epic | [E66 Run the Week](README.md) |
| Wave / slice | W65 / S65.1 |
| Stories | US-66.1 |
| Manual | [`sb-space(5)`](../../manual/sb-space.5.md), [`sb-connector(3)`](../../manual/sb-connector.3.md) |
| Laws | LAW-01, LAW-07, LAW-14 |
| Depends on | SB-6601, SB-1105, SB-610, SB-4507 |
| Status | Done |

## Why

The numbers a team runs on already sit in sheets, QuickBooks, HubSpot, trackers and the brain's own counts, and nothing reads them as a measure.

## Acceptance criteria

- [x] A metric's source is a sheet column, a QuickBooks report line, a HubSpot field, a ticket count or one of the brain's own counts, each computed by code
- [x] Values are computed in the notify job each week and kept in `state/metrics/`, numbers only, with no document text
- [x] A viewer who can't open a metric's source gets no value for it

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Source kinds and their code
- [x] `state/metrics/`
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: planned.

2026-11-28: built. Sources `sheet` (the table tool's code over a sheet the owner opens whole, by period with `date_column`), `quickbooks` (a report line per month), `hubspot` and `tickets` (records the space holds that the owner can open), and `brain` (`requests_overdue`, `questions_open`, `goals_at_risk`, `first_reply_days`). The notify job's business tick (`Cell.RunBusiness`) computes each metric once an ISO week as its owner into `state/metrics/spc_NAME.json`, numbers and document ids only. Deviation: `policy_read_share` and `found_nothing` are left out of the brain's measures; the four above cover the queue and goals.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
