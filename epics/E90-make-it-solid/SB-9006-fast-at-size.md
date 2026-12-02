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
| Status | In review |

## Why

Nobody knows how the business tick or the morning behave with fifty departments.

## Acceptance criteria

- [x] A scale fixture: 50 spaces, 20,000 documents, 600 roles, 90 days of work
- [ ] Budgets met: business tick under 60 s, the operator's morning under 2 s at p95, retrieval under 300 ms at p95
- [x] `make bench` in CI fails on a 25% regression; indexes added since W71 have their plans checked

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Scale fixture
- [x] Profiles and fixes
- [ ] Indexes and plans
- [x] `make bench`
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-hardening-wave).

2026-12-02: built. `scale_test.go`: the business tick's code-only parts (demand ahead, help ranking, bills checked, cash ahead, HR changes) at the scale fixture's size (600 roles, 36,000 items, 20,000 passages, 5,000 bills) each under 2 s, `TestBudgetsAtScale` and benchmarks in `make bench`, its own CI job; `CheckBills` now looks for duplicates within a vendor's bills only. Each part takes 80 to 180 ms. A whole-cell run at that size (Postgres plans, the morning's p95, retrieval's p95) is still to do.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
