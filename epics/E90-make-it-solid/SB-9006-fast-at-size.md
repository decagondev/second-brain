---
title: "SB-9006: Fast at a company's size"
summary: "Nobody knows how the business tick or the morning behave with fifty departments."
---

# SB-9006: Fast at a company's size

| Field | Value |
|---|---|
| Epic | [E90 Make It Solid](README.md) |
| Wave / slice | W89 / S89.3 |
| Stories | US-90.1 |
| Manual | [`sb-observability(7)`](../../manual/sb-observability.7.md) |
| Laws | none changed |
| Depends on | SB-2906, SB-6406 |
| Status | Open |

## Why

Nobody knows how the business tick or the morning behave with fifty departments.

## Acceptance criteria

- [ ] A scale fixture: 50 spaces, 20,000 documents, 600 roles, 90 days of work
- [ ] Budgets met: business tick under 60 s, the operator's morning under 2 s at p95, retrieval under 300 ms at p95
- [ ] `make bench` in CI fails on a 25% regression; indexes added since W71 have their plans checked

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Scale fixture
- [ ] Profiles and fixes
- [ ] Indexes and plans
- [ ] `make bench`
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-hardening-wave).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
