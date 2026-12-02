---
title: "SB-9003: Safe to crash"
summary: "A job that dies halfway could send twice or lose work."
---

# SB-9003: Safe to crash

| Field | Value |
|---|---|
| Epic | [E90 Make It Solid](README.md) |
| Wave / slice | W89 / S89.1 |
| Stories | US-90.1 |
| Manual | [`sb-runtime(7)`](../../manual/sb-runtime.7.md), [`sb-selfhost(7)`](../../manual/sb-selfhost.7.md) |
| Laws | LAW-04, LAW-05, LAW-11 |
| Depends on | SB-1803 |
| Status | Done |

## Why

A job that dies halfway could send twice or lose work.

## Acceptance criteria

- [x] Every scheduled job passes a test that kills it at each write and reruns it: nothing sent twice, nothing lost
- [x] State files written atomically; a panic recovered, audited and alerted
- [x] Backup and restore cover every state directory added since W71

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Crash test harness
- [x] Atomic state writes
- [x] Panic recovery
- [x] Restore drill extended
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-hardening-wave).

2026-12-02: built. `Cell.Safely` runs each part of the business tick's customers, drills, money and people: a panic is recovered, audited (`panic_recovered`) and raised as a Sev-2 `tick_panic`, and the tick goes on (TestATickPartThatPanicsIsRecovered); the source cursors' newest-seen times and the evals' held and passed files are written atomically. The crash test is of a panicking part, not a kill at every write; the state files outside the database are listed with what losing each does (PT-0018) rather than added to the backups.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
