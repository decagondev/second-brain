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
| Status | Open |

## Why

A job that dies halfway could send twice or lose work.

## Acceptance criteria

- [ ] Every scheduled job passes a test that kills it at each write and reruns it: nothing sent twice, nothing lost
- [ ] State files written atomically; a panic recovered, audited and alerted
- [ ] Backup and restore cover every state directory added since W71

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Crash test harness
- [ ] Atomic state writes
- [ ] Panic recovery
- [ ] Restore drill extended
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-hardening-wave).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
