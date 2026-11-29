---
title: "SB-6905: Numbers that explain themselves"
summary: "A metric is red or green, but nothing says which of its parts moved it or what else happened that week."
---

# SB-6905: Numbers that explain themselves

| Field | Value |
|---|---|
| Epic | [E69 Strategy You Can Trace](README.md) |
| Wave / slice | W68 / S68.3 |
| Stories | US-69.3 |
| Manual | [`sb-departments(7)`](../../manual/sb-departments.7.md), [`sb-api(3)`](../../manual/sb-api.3.md) |
| Laws | LAW-14, LAW-35 |
| Depends on | SB-6601, SB-6603 |
| Status | Open |

## Why

A metric is red or green, but nothing says which of its parts moved it or what else happened that week.

## Acceptance criteria

- [ ] A metric's `formula:` over other metrics is parsed and computed by code
- [ ] When it moves, code ranks each driver's share of the change by substitution, with the method named
- [ ] **That week** lists the week's decisions, incidents and updates, labelled as not causes; a driver the viewer can't open is counted

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] The formula parser
- [ ] Driver shares
- [ ] **That week**
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
