---
title: "SB-7902: A knowledge check before it starts"
summary: "Hiring checks agreement with past work, not whether the agent can find and use its role's knowledge, and probation ends on the calendar."
---

# SB-7902: A knowledge check before it starts

| Field | Value |
|---|---|
| Epic | [E79 Agents That Know the Company](README.md) |
| Wave / slice | W78 / S78.1 |
| Stories | US-79.1 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-evals(7)`](../../manual/sb-evals.7.md) |
| Laws | LAW-14, LAW-37 |
| Depends on | SB-7901, SB-6306, SB-7504 |
| Status | Done |

## Why

Hiring checks agreement with past work, not whether the agent can find and use its role's knowledge, and probation ends on the calendar.

## Acceptance criteria

- [x] Ten questions with expected cites are drafted from the pack, and the holder edits them
- [x] The hiring checklist needs 8 of 10 answered with an expected cite and a passing citation check
- [x] Probation ends only on a passed retest and at least the space's median accepted-unedited rate, else 2 more weeks

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Question drafting on the small tier
- [x] The check in `hireChecks`
- [x] Probation retest and extension
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [30-finish-know-learn.md](../../docs/30-finish-know-learn.md#the-twenty-features).

2026-11-30: built. `ask.Knowledge`, `KnowledgeQuestion`, `draftKnowledge` (by code from the pack, not the small tier: a question per document, newest first), `EditKnowledge`, `RunKnowledge` as the agent's person, the `knowledge` check at `MinKnowledgeShare`, `EndProbations` in the business tick (retest on the pack as it stands, `belowMedian`, `ProbationExtendDays`); `PUT /v1/spaces/NAME/hires/ID/knowledge`, `POST /v1/spaces/NAME/hires/ID/knowledge/run`. Tested in TestKnowledgeQuestionsComeFromThePack and TestAgentsThatKnowTheCompanyThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
