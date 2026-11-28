---
title: "SB-6307: Compare before you turn it on"
summary: "A retrieval setting would be turned on because a paper says so, not because it helps this company."
---

# SB-6307: Compare before you turn it on

| Field | Value |
|---|---|
| Epic | [E63 Sharper Answers](README.md) |
| Wave / slice | W62 / S62.2 |
| Stories | US-63.2 |
| Manual | [`sb-eval(1)`](../../manual/sb-eval.1.md), [`sb-evals(7)`](../../manual/sb-evals.7.md), [`sb-approvals(7)`](../../manual/sb-approvals.7.md) |
| Laws | LAW-16 |
| Depends on | SB-6306, SB-3101 |
| Status | Done |

## Why

A retrieval setting would be turned on because a paper says so, not because it helps this company.

## Acceptance criteria

- [x] `sb retrieval compare --space NAME --with rerank|context|stemming|exact` runs the kept cases and found-nothing questions with and without the setting
- [x] It prints recall at 5 and 10, the 95th percentile of time and the cost per answer, and writes nothing to the index
- [x] `--propose` opens the manifest change with the result; a proposal that turns on a retrieval setting without a result is refused

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] `sb retrieval compare`
- [x] Proposal check
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: built. `Agent.Compare` with `WithSettings`, `POST|GET /v1/admin/retrieval/compare`, `state/retrieval/compare/`, `sb retrieval compare`, and the proposal check in `api.Stewards.submit`: a proposal that turns on a retrieval setting needs a comparison no older than 30 days and carries `compared`. Deviations: it compares the query-time settings `rerank` and `exact` (an `ingest.context` change rebuilds the index and shows in the weekly recall); found-nothing questions aren't replayed, since traces keep no question text; and there is no `--propose` flag, because a proposal is a steward's and finds the kept result itself. Tested in TestTestQuestionsAndCompare and TestTestQuestionsAndCompareThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
