---
title: "SB-9606: Backups proven every week"
summary: "The restore drill runs monthly on the box only and checks that tables exist, not that the copy is sound."
---

# SB-9606: Backups proven every week

| Field | Value |
|---|---|
| Epic | [E96 Hard to Break](README.md) |
| Wave / slice | W95 / S95.2 |
| Stories | US-96.2 |
| Manual | [`sb-selfhost(7)`](../../manual/sb-selfhost.7.md), [`sb-observability(7)`](../../manual/sb-observability.7.md) |
| Laws | LAW-13, LAW-17 |
| Depends on | SB-1803, SB-1508 |
| Status | Open |

## Why

The restore drill runs monthly on the box only and checks that tables exist, not that the copy is sound.

## Acceptance criteria

- [ ] The drill weekly on every kind of cell (the box's timer, and the jobs service elsewhere)
- [ ] The copy's audit chain verifies and its row counts are within 1% of the live database's at dump time
- [x] Health warns after 9 days and fails after 16 or on a failed drill; the admin's week and the setup checklist show it

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] The drill's new checks
- [ ] The jobs-service drill
- [x] Health and tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-03: proposed. The full description is in [35-learn-setup-sturdy.md](../../docs/35-learn-setup-sturdy.md#the-twenty-features).

2026-12-03: the box's part built. `sb-selfhost-drill.timer` weekly (Sundays 03:30); `dbdump.sh` counts each table's rows just before the dump (`NAME.dump.rows`), and `restore.sh --drill` fails when any table's copy differs by more than 1% and records `rows`; `box.DrillWarn` 9 days and `DrillFail` 16; the admin's week has a line while the drill warns or fails; the setup checklist already wants one within 8 days. Left open: the copy's audit chain isn't verified by the drill (a real restore does it), and a managed cell's drill belongs with its platform's Postgres (SB-1508's GCP side).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
