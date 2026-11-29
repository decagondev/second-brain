---
title: "SB-6906: Early warnings"
summary: "A metric only warns once it's red, when it's too late to act this quarter."
---

# SB-6906: Early warnings

| Field | Value |
|---|---|
| Epic | [E69 Strategy You Can Trace](README.md) |
| Wave / slice | W68 / S68.3 |
| Stories | US-69.3 |
| Manual | [`sb-departments(7)`](../../manual/sb-departments.7.md) |
| Laws | LAW-14 |
| Depends on | SB-6601, SB-6604 |
| Status | Open |

## Why

A metric only warns once it's red, when it's too late to act this quarter.

## Acceptance criteria

- [ ] Code projects each metric's pace to its quarter target and its usual range from 13 weeks
- [ ] Off pace or out of range warns the owner once, with the method and numbers
- [ ] A metric with fewer than 4 weeks of values warns nothing

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Pace and usual range
- [ ] The warning
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
