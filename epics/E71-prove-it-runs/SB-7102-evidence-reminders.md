---
title: "SB-7102: Evidence as you go"
summary: "Missing evidence is found at audit time."
---

# SB-7102: Evidence as you go

| Field | Value |
|---|---|
| Epic | [E71 Prove It Runs](README.md) |
| Wave / slice | W70 / S70.1 |
| Stories | US-71.1 |
| Manual | [`sb-departments(7)`](../../manual/sb-departments.7.md) |
| Laws | LAW-15 |
| Depends on | SB-7101, SB-6804 |
| Status | Done |

## Why

Missing evidence is found at audit time.

## Acceptance criteria

- [x] A control missing evidence two weeks before a period ends reminds its owner once
- [x] A missed period proposes an issue, two a risk
- [x] A vacant owner role sends it to the stewards

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] The reminder
- [x] Issues and risks
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned.

2026-11-29: built. `Stewards.ControlsDue` in the business tick (`Cell.prove`): a reminder to the owner role's holders, or the stewards for a vacant one, in a period's last 14 days (notify kind `due`); an issue for a missed period and a risk for two (`ProposeIssue`, `ProposeRisk`), each once. Tested in TestProveItRunsThroughARunningCell (the reasons) and TestParseControlAndPeriods.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
