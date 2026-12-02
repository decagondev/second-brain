---
title: "SB-8507: What customers keep asking"
summary: "The questions customers keep asking with no cleared answer stay unanswered."
---

# SB-8507: What customers keep asking

| Field | Value |
|---|---|
| Epic | [E85 Keep Promises to Customers](README.md) |
| Wave / slice | W84 / S84.2 |
| Stories | US-85.2 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-14, LAW-29, LAW-30, LAW-45 (proposed) |
| Depends on | SB-4205, SB-8505, SB-6605, SB-8107 |
| Status | Done |

## Why

The questions customers keep asking with no cleared answer stay unanswered.

## Acceptance criteria

- [x] Each month a question asked 3 or more times with nothing cleared gets a cleared-note draft from people's answers, for the holder to edit and a steward to publish
- [x] A theme that rises by half goes on the issues list with its tickets

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Monthly grouping
- [x] Cleared-note draft
- [x] Issue on a rising theme
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [32-team-customers-drills.md](../../docs/32-team-customers-drills.md#the-twenty-features).

2026-12-02: built. `CustomerGaps` on the month's first day (`gapWords`, a `customer-answer` draft with `audience: customers` front matter, `ProposeIssue` for a rising theme). The draft lists what customers asked for a holder to answer; no model writes it. Tested in TestKeepPromisesToCustomersThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
