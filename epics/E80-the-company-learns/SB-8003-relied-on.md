---
title: "SB-8003: What the staff relies on"
summary: "Stewards can't tell which documents the AI staff depends on, so the critical ones aren't reviewed first."
---

# SB-8003: What the staff relies on

| Field | Value |
|---|---|
| Epic | [E80 The Company Learns](README.md) |
| Wave / slice | W79 / S79.1 |
| Stories | US-80.1 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-space(5)`](../../manual/sb-space.5.md) |
| Laws | LAW-14, LAW-35 |
| Depends on | SB-7903, SB-3105, SB-6805 |
| Status | Done |

## Why

Stewards can't tell which documents the AI staff depends on, so the critical ones aren't reviewed first.

## Acceptance criteria

- [x] `?section=relied` ranks a space's documents by cites in acts and steps over 30 days
- [x] Each line shows owner, review date and the agents and procedures using it; ones due in 14 days are marked
- [x] The business review lists the top five, showing only what the reader can open

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Review section
- [x] Business review line
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [30-finish-know-learn.md](../../docs/30-finish-know-learn.md#the-twenty-features).

2026-11-30: built. `ask.Relied`, `ReliedSource`, `ReliedList` from acts' `ReliedOn` (SB-7903), `ReliedDays`, `ReliedDueDays`; `GET /v1/spaces/NAME/relied` rather than a review-list section; the business review's AI staff section lists the top five. Tested in TestTheCompanyLearnsThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
