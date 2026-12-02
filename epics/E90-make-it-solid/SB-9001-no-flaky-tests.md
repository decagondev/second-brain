---
title: "SB-9001: No flaky tests"
summary: "A test that fails now and then teaches everyone to ignore red."
---

# SB-9001: No flaky tests

| Field | Value |
|---|---|
| Epic | [E90 Make It Solid](README.md) |
| Wave / slice | W89 / S89.1 |
| Stories | US-90.1 |
| Manual | [`sb-observability(7)`](../../manual/sb-observability.7.md) |
| Laws | LAW-05, LAW-11 |
| Depends on | SB-1402 |
| Status | Open |

## Why

A test that fails now and then teaches everyone to ignore red.

## Acceptance criteria

- [ ] TestAuditStreamToASIEM and TestUnhelpfulAnswerQueue fixed, and every known time-of-day test on a fake clock
- [ ] A check that no test reads the wall clock unless marked
- [ ] `make flaky` runs the cell and law suites 20 times shuffled under the race detector each night; a flake is a BUG entry, never a retry

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Fix the two known flakes
- [ ] Wall-clock check
- [ ] `make flaky` and its CI job
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-hardening-wave).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
