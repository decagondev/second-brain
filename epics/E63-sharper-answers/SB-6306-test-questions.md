---
title: "SB-6306: Test questions from your own documents"
summary: "Nothing measures retrieval on a company's own documents; evals run on fixtures."
---

# SB-6306: Test questions from your own documents

| Field | Value |
|---|---|
| Epic | [E63 Sharper Answers](README.md) |
| Wave / slice | W62 / S62.2 |
| Stories | US-63.2 |
| Manual | [`sb-evals(7)`](../../manual/sb-evals.7.md), [`sb-space(5)`](../../manual/sb-space.5.md) |
| Laws | LAW-06, LAW-26 |
| Depends on | SB-4401 |
| Status | Done |

## Why

Nothing measures retrieval on a company's own documents; evals run on fixtures.

## Acceptance criteria

- [x] Once a week the batch tier drafts up to 20 questions per space from sampled documents, each with its expected document; a steward keeps or discards each in the review list
- [x] Each kept case runs as a person who can open its document and records recall at 5 and 10 and the expected document's rank; a retired or deleted document drops its case
- [x] Health and the space's review show recall per space and warn when it drops by a tenth week on week

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Drafted cases and the review list
- [x] Recall runs and health
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: built. `ask/recall.go`: `DraftTestQuestions` (prompt `test-question`, up to 20 a week per space, at most 200 held), `TestQuestions`, `DecideTestQuestion`, `Agent.Rank` (no model call, as the steward), `RecallOf`, `RecallDropped`; test questions (`rq_`) never run as release cases. The evals job drafts weekly and measures every run into `state/evals/recall.json`; health carries `recall` and `/metrics` `recall:SPACE`. `GET|POST /v1/spaces/NAME/test-questions`, and **Test questions** on the review list. Deviation: drafting runs in the evals job, not the notify job. Tested in TestTestQuestionsAndCompare, TestTestQuestionsAndCompareThroughARunningCell and sharper.test.tsx.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
