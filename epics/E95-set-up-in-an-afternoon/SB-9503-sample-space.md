---
title: "SB-9503: Try it before your data arrives"
summary: "A real cell has nothing to ask about until its first sync drains, which can take days."
---

# SB-9503: Try it before your data arrives

| Field | Value |
|---|---|
| Epic | [E95 Set Up in an Afternoon](README.md) |
| Wave / slice | W94 / S94.1 |
| Stories | US-95.1 |
| Manual | [`sb-tenant(5)`](../../manual/sb-tenant.5.md), [`sb-space(1)`](../../manual/sb-space.1.md), [`sb-laws(7)`](../../manual/sb-laws.7.md) |
| Laws | LAW-01, LAW-14, LAW-50 (proposed) |
| Depends on | SB-9203, SB-9501 |
| Status | Open |

## Why

A real cell has nothing to ask about until its first sync drains, which can take days.

## Acceptance criteria

- [ ] `sample: true` or `sb space add-sample` loads the synthetic company into a `sample` space for admins and the pilot group
- [ ] Every cite says Sample; LAW-50 (proposed) keeps it out of company answers, reports, evals, recall, space budgets and agent runs
- [ ] `sb space remove-sample` removes every chunk, trace link, saved answer and share, with one audit row

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] The sample space and its loader
- [ ] Removal and its audit row
- [ ] The law test
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-03: proposed. The full description is in [35-learn-setup-sturdy.md](../../docs/35-learn-setup-sturdy.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
