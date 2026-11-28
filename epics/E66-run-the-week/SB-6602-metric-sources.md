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
| Status | Open |

## Why

The numbers a team runs on already sit in sheets, QuickBooks, HubSpot, trackers and the brain's own counts, and nothing reads them as a measure.

## Acceptance criteria

- [ ] A metric's source is a sheet column, a QuickBooks report line, a HubSpot field, a ticket count or one of the brain's own counts, each computed by code
- [ ] Values are computed in the notify job each week and kept in `state/metrics/`, numbers only, with no document text
- [ ] A viewer who can't open a metric's source gets no value for it

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Source kinds and their code
- [ ] `state/metrics/`
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: planned.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
