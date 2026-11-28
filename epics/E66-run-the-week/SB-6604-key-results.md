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
| Status | Open |

## Why

A goal's progress is whatever its owner last wrote; it isn't tied to any number.

## Acceptance criteria

- [ ] A goal's `key_results:` names up to 5 metrics with their quarter targets, and the goals tree shows each one's progress
- [ ] The goal check-in quotes its key results, and key results red two weeks running mark the goal at risk and tell its owner once
- [ ] A goal with no key results is unchanged

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] `key_results` front matter
- [ ] At-risk marking and notice
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: planned.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
