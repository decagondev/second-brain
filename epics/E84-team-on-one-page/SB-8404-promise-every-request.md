---
title: "SB-8404: A promise on every request"
summary: "A promise is kept on work items only; a request to a role with no working agent stays a question."
---

# SB-8404: A promise on every request

| Field | Value |
|---|---|
| Epic | [E84 The Team on One Page](README.md) |
| Wave / slice | W83 / S83.2 |
| Stories | US-84.2 |
| Manual | [`sb-space(5)`](../../manual/sb-space.5.md), [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-35, LAW-38, LAW-44 (proposed) |
| Depends on | SB-8302, SB-4507 |
| Status | Done |

## Why

A promise is kept on work items only; a request to a role with no working agent stays a question.

## Acceptance criteria

- [x] A request that becomes a question to the holder carries `answer_within:`, nudged at 75% and climbing when missed
- [x] The shorter of a promise and the space's service level is the one clock
- [x] The monthly review counts both kinds of request per role

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Promise on questions
- [x] One clock
- [x] Review counts
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [32-team-customers-drills.md](../../docs/32-team-customers-drills.md#the-twenty-features).

2026-12-02: built. `RequestMeta.PromisedBy/Nudged/Climbed` set in `RequestTo` for a request to a role, `Due` never later; `TakeRequest` carries it to the item; `promisedQuestions` and `questionPromises` in the business tick; `PromisesOf` counts questions too. Tested in TestTheTeamOnOnePageThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
