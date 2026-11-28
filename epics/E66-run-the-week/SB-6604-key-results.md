---
title: "SB-6604: Key results that move themselves"
summary: "A goal's progress is whatever its owner last wrote; it isn't tied to any number."
---

# SB-6604: Key results that move themselves

| Field | Value |
|---|---|
| Epic | [E66 Run the Week](README.md) |
| Wave / slice | W65 / S65.1 |
| Stories | US-66.1 |
| Manual | [`sb-departments(7)`](../../manual/sb-departments.7.md) |
| Laws | LAW-14, LAW-35 |
| Depends on | SB-6601, SB-4207 |
| Status | Done |

## Why

A goal's progress is whatever its owner last wrote; it isn't tied to any number.

## Acceptance criteria

- [x] A goal's `key_results:` names up to 5 metrics with their quarter targets, and the goals tree shows each one's progress
- [x] The goal check-in quotes its key results, and key results red two weeks running mark the goal at risk and tell its owner once
- [x] A goal with no key results is unchanged

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] `key_results` front matter
- [x] At-risk marking and notice
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: planned.

2026-11-28: built. Goal front matter `key_results: Metric=target, …` (at most 5), `Goal.KeyResults` and `Goal.AtRisk` from the scorecard the person sees, notify kind `goal` to the owner once a week while red two periods running, and the check-in's question quotes them (`Stewards.KeyResultLine`).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
