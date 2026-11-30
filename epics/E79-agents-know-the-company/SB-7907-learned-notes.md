---
title: "SB-7907: What the agents learn, written down"
summary: "What a person tells an agent mid-run stays in one item, so the next agent and person ask again."
---

# SB-7907: What the agents learn, written down

| Field | Value |
|---|---|
| Epic | [E79 Agents That Know the Company](README.md) |
| Wave / slice | W78 / S78.2 |
| Stories | US-79.2 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-approvals(7)`](../../manual/sb-approvals.7.md) |
| Laws | LAW-14, LAW-28, LAW-29 |
| Depends on | SB-7205, SB-7406, SB-1705, SB-3707 |
| Status | Done |

## Why

What a person tells an agent mid-run stays in one item, so the next agent and person ask again.

## Acceptance criteria

- [x] An answer or correction seen twice in 30 days in a space is drafted as a note citing both items
- [x] The space's steward publishes it; an agent never does, and an unpublished draft is never retrieved
- [x] Once published, the next run cites it instead of asking

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Repeat detection by `Stewards.similar`
- [x] Note draft with `asked_by` and `edited_by`
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [30-finish-know-learn.md](../../docs/30-finish-know-learn.md#the-twenty-features).

2026-11-30: built. `ask.AnsweredQuestion`, `WorkItem.Answered`, `Stewards.learn` in `AnswerWork`, `DraftLearned`, `LearnDays`; the draft is asked by the person who answered, as precedents are (SB-7206). Corrections (SB-7406) aren't drafted as notes here; they already propose rules and eval cases. Tested in TestAgentsThatKnowTheCompanyThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
