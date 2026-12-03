---
title: "SB-9601: Check before you upgrade"
summary: "The updater checks a release's signature, not whether this cell's configuration, backups and gates are fit for it."
---

# SB-9601: Check before you upgrade

| Field | Value |
|---|---|
| Epic | [E96 Hard to Break](README.md) |
| Wave / slice | W95 / S95.1 |
| Stories | US-96.1 |
| Manual | [`sb-selfhost(7)`](../../manual/sb-selfhost.7.md), [`sb-release(1)`](../../manual/sb-release.1.md), [`sb-runtime(7)`](../../manual/sb-runtime.7.md) |
| Laws | LAW-17 |
| Depends on | SB-1505, SB-3206, SB-9107 |
| Status | Done |

## Why

The updater checks a release's signature, not whether this cell's configuration, backups and gates are fit for it.

## Acceptance criteria

- [x] `sb selfhost preflight --to RELEASE`: config under the new schema, a backup under 24 hours, the drill, disk runway, nothing in flight, gates current
- [x] The updater runs it before admitting a release and refuses with each reason and fix
- [x] `--force` proceeds and is audited; the result is on health and in the admin's week

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] The preflight
- [x] The updater's refusal and `--force`
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-03: proposed. The full description is in [35-learn-setup-sturdy.md](../../docs/35-learn-setup-sturdy.md#the-twenty-features).

2026-12-03: built. `internal/core/preflight` judges the config, a dump under 24 hours, a drill within 16 days, 14 days of disk runway, no batches waiting and every route's gate for the release; `wire.PreflightFacts` gathers them from the state directory. `runtime.Updater.Preflight/Force/Record` runs it only when a service would move, refusing with `EPREFLIGHT` and each reason and fix; `sb-updater --force REASON` and `update.sh --force REASON` go ahead, the record in `state/preflight/last.json` is audited once by the cell's hourly pass (kind `release`, `forced`), health `preflight` and the admin's week show it. `sb selfhost preflight --config FILE [--to RELEASE]`. Narrowed: the schema is the checking binary's, so run the new release's `sb`; `--to` defaults to that `sb`'s release. Backups, drill and disk are checked on a box only. Laws: LAW-06 (an unreadable batch store isn't empty, a missing gate isn't a pass), tested in TestUpdaterRefusesACellNotReadyForTheRelease.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
