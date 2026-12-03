---
title: "SB-9604: A question asked every hour"
summary: "Nobody notices a broken answer path until a person asks and gets nothing."
---

# SB-9604: A question asked every hour

| Field | Value |
|---|---|
| Epic | [E96 Hard to Break](README.md) |
| Wave / slice | W95 / S95.2 |
| Stories | US-96.2 |
| Manual | [`sb-observability(7)`](../../manual/sb-observability.7.md), [`sb-runtime(7)`](../../manual/sb-runtime.7.md) |
| Laws | LAW-14, LAW-50 (proposed) |
| Depends on | SB-9406, SB-6406 |
| Status | Done |

## Why

Nobody notices a broken answer path until a person asks and gets nothing.

## Acceptance criteria

- [x] The jobs service asks the help space a fixed question hourly, end to end, as a service identity
- [x] Health `probe` shows the last result and its parts; two failures in a row alert and reach the admin's week
- [x] Probe traces are left out of reports and budgets and keep no answer text; it never reads a company space

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] The probe job
- [x] Health and the alert
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-03: proposed. The full description is in [35-learn-setup-sturdy.md](../../docs/35-learn-setup-sturdy.md#the-twenty-features).

2026-12-03: built. The `probe` job (hourly, minute 20) runs `Cell.RunProbe`: the help space's member agent with no trace store, no usage meter and no personal limit, as `sys_probe`, asks a fixed question; `state/probe/last.json` keeps whether it answered with a cite, the cites, the milliseconds and a fixed reason. Health `probe`, a Sev-2 `probe_failed` once at two failures in a row, the admin's week line, `/metrics` `probe`. Narrowed: the probe keeps no trace at all rather than a marked one, and its model tokens are real spend, so they reach the provider's bill. Laws: LAW-50 (its own index over the manual; TestTheHourlyProbe checks no trace is kept).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
