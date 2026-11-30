---
title: "SB-8102: Questions and changes drafted by a model"
summary: "Knowledge questions are a question per document, and procedure changes and duty drafts name a step without writing the change."
---

# SB-8102: Questions and changes drafted by a model

| Field | Value |
|---|---|
| Epic | [E81 Close the Loops](README.md) |
| Wave / slice | W80 / S80.1 |
| Stories | US-81.1 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-evals(7)`](../../manual/sb-evals.7.md) |
| Laws | LAW-14, LAW-28, LAW-29 |
| Depends on | SB-7802, SB-7902, SB-8001, SB-5601 |
| Status | Done |

## Why

Knowledge questions are a question per document, and procedure changes and duty drafts name a step without writing the change.

## Acceptance criteria

- [x] The small tier drafts the ten questions; a question citing outside the pack is replaced by a code-drafted one
- [x] The `sop-steps` agent writes procedure changes and duty drafts, cited and AI-marked
- [x] With the model off or ungated, both fall back to code drafts and say so; the prompt carries the pack's cites

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Model-drafted knowledge questions with cite checks
- [x] `sop-steps` drafts for changes and duties
- [x] Fallback and tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: proposed. The full description is in [31-close-prove-team.md](../../docs/31-close-prove-team.md#the-twenty-features).

2026-11-30: built. `draftKnowledgeQuestions` with the `knowledge-question` prompt (`draftOneKnowledge`: the passage is P1 and only P1 may be cited), `KnowledgeQuestion.By`; `changeByModel` runs `sop-steps` as the procedure's `owner:` through `AgentDraft` (kind `procedure-change` allowed), else code's text with `CodeDraftedNote`; `withJobBrief` puts `PackLine0` and the pack's doc keys first for any hired agent. Duty drafts were already the `sop-steps` agent's (SB-7802). The extractive model drafts knowledge questions from the words alone. Tested in TestAKnowledgeQuestionCitesOnlyItsPassage, TestKnowledgeQuestionsFallBackToCodeWithNoModel and TestCloseTheLoopsThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
