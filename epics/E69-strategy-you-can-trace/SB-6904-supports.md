---
title: "SB-6904: Every goal traces up"
summary: "A goal that supports nothing in the plan goes unnoticed."
---

# SB-6904: Every goal traces up

| Field | Value |
|---|---|
| Epic | [E69 Strategy You Can Trace](README.md) |
| Wave / slice | W68 / S68.2 |
| Stories | US-69.2 |
| Manual | [`sb-departments(7)`](../../manual/sb-departments.7.md), [`sb-api(3)`](../../manual/sb-api.3.md) |
| Laws | LAW-24, LAW-35 |
| Depends on | SB-6903 |
| Status | Open |

## Why

A goal that supports nothing in the plan goes unnoticed.

## Acceptance criteria

- [ ] Goals, metrics and projects name the target they `support:`
- [ ] The plan shows each target with what supports it, and a viewer who can't open a goal sees it counted
- [ ] Targets with nothing under them and goals that support nothing are on the steward's review list

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] `supports:` front matter
- [ ] The plan's tree
- [ ] The review list section
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
