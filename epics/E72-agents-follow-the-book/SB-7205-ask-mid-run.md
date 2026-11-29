---
title: "SB-7205: Ask a person mid-run"
summary: "An agent that is unsure can only finish with what it has or give up; it can't stop, ask its person and go on."
---

# SB-7205: Ask a person mid-run

| Field | Value |
|---|---|
| Epic | [E72 Agents That Follow the Book](README.md) |
| Wave / slice | W71 / S71.2 |
| Stories | US-72.2 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-ask(3)`](../../manual/sb-ask.3.md) |
| Laws | LAW-09, LAW-12, LAW-29 |
| Depends on | SB-4901, SB-4903, SB-7203, SB-7204 |
| Status | Done |

## Why

An agent that is unsure can only finish with what it has or give up; it can't stop, ask its person and go on.

## Acceptance criteria

- [x] A run can stop at a checkpoint with one question to its human fallback and goes on from there when answered
- [x] No cite, a failed check, a rule near its limit or no procedure and no precedent asks by code
- [x] An unanswered question climbs after `answer_within`; a fourth question hands the item back

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Checkpoint and resume on work items
- [x] Answer from inbox, chat DM or email link
- [x] Climb to `reports_to` then the stewards
- [x] Tests for resume without repeating steps
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned. The full description is in [28-book-orchestrate-act.md](../../docs/28-book-orchestrate-act.md#the-twenty-features).

2026-11-29: built. `HeadQuestion`, `askPerson` (no cite, a failed check, a rule near its limit, nothing fits; a fourth hands it back), `AnswerWork` at `POST /v1/me/work/ID/answer` going on from the checkpoint with the answer as the person's words, `SweepWork` climbing to the `reports_to` holders and then the stewards after `answer_within`, notify kind `business`. Tested in TestAgentsFollowTheBookThroughARunningCell. Deviation: a question is answered in the web app or from its notification's link; a chat DM links there.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
