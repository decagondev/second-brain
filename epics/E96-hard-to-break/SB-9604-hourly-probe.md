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
| Status | Open |

## Why

Nobody notices a broken answer path until a person asks and gets nothing.

## Acceptance criteria

- [ ] The jobs service asks the help space a fixed question hourly, end to end, as a service identity
- [ ] Health `probe` shows the last result and its parts; two failures in a row alert and reach the admin's week
- [ ] Probe traces are left out of reports and budgets and keep no answer text; it never reads a company space

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] The probe job
- [ ] Health and the alert
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-03: proposed. The full description is in [35-learn-setup-sturdy.md](../../docs/35-learn-setup-sturdy.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
