---
title: "SB-6805: The monthly business review"
summary: "The leadership team has no one cited picture of the numbers, goals, risks and dates."
---

# SB-6805: The monthly business review

| Field | Value |
|---|---|
| Epic | [E68 Dates, Risks and Reports](README.md) |
| Wave / slice | W67 / S67.2 |
| Stories | US-68.2 |
| Manual | [`sb-space(5)`](../../manual/sb-space.5.md), [`sb-departments(7)`](../../manual/sb-departments.7.md) |
| Laws | LAW-14, LAW-24, LAW-29, LAW-32 |
| Depends on | SB-6603, SB-6802, SB-6804 |
| Status | Done |

## Why

The leadership team has no one cited picture of the numbers, goals, risks and dates.

## Acceptance criteria

- [x] `business_review: true` on a parent space drafts on the first working day of each month: scorecard, goals, budget against actual, top risks, dates in the next 90 days, decisions and open issues
- [x] Every line is cited or counted, every number is the code's value, and the highest label goes with it
- [x] It waits as a draft for the stewards; nothing is published until they do

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] sb-space(5) `business_review`
- [x] The review drafter
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: planned.

2026-11-28: built. sb-space(5) `business_review: true`; `Stewards.DraftReview` drafts by code, as the first steward across the company, on the first working day of the month: scorecard, goals and key results, budget against actual from QuickBooks lines and budgets, top risks, the branch's dates, decisions and issues; `SavedThread.Lines` keep each line's documents; label first; published under `notes/NAME/reviews/`. Fixed BUG-0033 on the way: the folder connector refused notes under `goals/`, so check-ins couldn't publish; it now takes `goals/`, `meetings/`, `reviews/` and `risks/`.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
