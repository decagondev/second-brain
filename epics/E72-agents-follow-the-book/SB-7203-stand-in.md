---
title: "SB-7203: A head for a role"
summary: "No agent owns a department's work, and nothing ties an agent to the person who answers for it."
---

# SB-7203: A head for a role

| Field | Value |
|---|---|
| Epic | [E72 Agents That Follow the Book](README.md) |
| Wave / slice | W71 / S71.2 |
| Stories | US-72.2 |
| Manual | [`sb-departments(7)`](../../manual/sb-departments.7.md), [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-ask(3)`](../../manual/sb-ask.3.md), [`sb-laws(7)`](../../manual/sb-laws.7.md) |
| Laws | LAW-12, LAW-31, LAW-37 (proposed) |
| Depends on | SB-6701, SB-6705, SB-7302 |
| Status | Done |

## Why

No agent owns a department's work, and nothing ties an agent to the person who answers for it.

## Acceptance criteria

- [x] A role may name its head agent, which runs only as its single consenting holder
- [x] The head reads nothing its holder couldn't, and stops within 10 seconds when they leave, change or withdraw
- [x] Its open items go to the stewards, and the next holder is asked

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] `role.agent` front matter
- [x] **Let the agent work as me**, audit kind `stand_in`, `/v1/me/agents`
- [x] Stop and move items on holder change and deprovisioning
- [x] LAW-37 law test `laws/law37.go`
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned. The full description is in [28-book-orchestrate-act.md](../../docs/28-book-orchestrate-act.md#the-twenty-features).

2026-11-29: built. `RoleMeta.Agent/AnswerWithin`, `StandIn`, `ask.StandInFor`, `Stewards.HeadOf` checked at every step, `LetWork`, `Withdraw`, `MyAgents`, `GET /v1/me/agents`, `PUT|DELETE /v1/me/agents/SPACE/ROLE`, audit `stand_in`, `SweepWork` moving a stopped head's items to the stewards and asking a single holder once (`StandInAsk`), web `MyAgents`; LAW-37 `laws/law37.go`. A head's asks don't count to its person's `asks_per_minute`. Tested in TestLAW37_AnAgentStandsInForOnePerson, TestSelfAHeadThatReachesPastItsPersonIsCaught and TestAgentsFollowTheBookThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
