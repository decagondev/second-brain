---
title: "SB-8905: Learn the role"
summary: "A new agent gets an induction pack; a new person learns the role the hard way."
---

# SB-8905: Learn the role

| Field | Value |
|---|---|
| Epic | [E89 One Workforce](README.md) |
| Wave / slice | W88 / S88.2 |
| Stories | US-89.2 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-01, LAW-14, LAW-30, LAW-44 |
| Depends on | SB-7901, SB-7902, SB-8003, SB-8006, SB-8407 |
| Status | Done |

## Why

A new agent gets an induction pack; a new person learns the role the hard way.

## Acceptance criteria

- [x] A new holder gets a cited path through the role's description, duties, procedures, binding decisions, handover and what it relies on
- [x] Self-checks drafted from the passages are marked by code against them
- [x] Progress is the learner's own until they share Finished

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Path builder
- [x] Self-checks
- [x] Private progress
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-twenty-features).

2026-12-02: built. `LearnRole` at `GET /v1/spaces/NAME/roles/ROLE/learn` (the induction pack in order and self-checks from `draftKnowledgeQuestions`), `CheckLearn` at `POST …/learn/check` (marked by word share against the passage, nothing kept), `FinishedLearning` at `POST …/learn/finished`; web `LearnPath` keeps progress in `localStorage`. Tested in TestOneWorkforceThroughARunningCell and web `workforce.test.tsx`.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
