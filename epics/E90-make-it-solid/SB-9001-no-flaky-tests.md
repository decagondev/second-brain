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
| Status | Done |

## Why

A test that fails now and then teaches everyone to ignore red.

## Acceptance criteria

- [x] TestAuditStreamToASIEM and TestUnhelpfulAnswerQueue fixed, and every known time-of-day test on a fake clock
- [x] A check that no test reads the wall clock unless marked
- [x] `make flaky` runs the cell and law suites 20 times shuffled under the race detector each night; a flake is a BUG entry, never a retry

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Fix the two known flakes
- [x] Wall-clock check
- [x] `make flaky` and its CI job
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-hardening-wave).

2026-12-02: built. TestAuditStreamToASIEM waits for the fake SIEM to have what was sent before taking it down and steps until the stream reports the failure (BUG-0038; a row in flight when a SIEM dies is lost to syslog, which has no acknowledgement); TestUnhelpfulAnswerQueue checks a word no id can hold (BUG-0039); `tools/check/wallclock.py`, a ratchet on unmarked `time.Now()` in tests (171, only down; a safe use is marked `wall clock ok`); `make flaky` and `.github/workflows/flaky.yml` nightly (20 shuffled race runs of the cell and law suites). The audit-stream test passed ten runs in a row. `make coverage` found a third: the connector kit's 800 ms ACL deadline failed under coverage instrumentation, so it holds only for an uninstrumented build (`testing.CoverMode`); `make coverage` is green, every core package at 75% or more. The ratchet holds the count rather than removing every wall-clock read at once.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
