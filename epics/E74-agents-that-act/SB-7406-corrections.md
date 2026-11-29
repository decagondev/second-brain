---
title: "SB-7406: Corrections that teach"
summary: "What people fix in an agent's work is lost, so the same mistake comes back."
---

# SB-7406: Corrections that teach

| Field | Value |
|---|---|
| Epic | [E74 Agents That Act](README.md) |
| Wave / slice | W73 / S73.2 |
| Stories | US-74.2 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-evals(7)`](../../manual/sb-evals.7.md), [`sb-departments(7)`](../../manual/sb-departments.7.md) |
| Laws | LAW-14, LAW-29 |
| Depends on | SB-7206, SB-6706, SB-4401 |
| Status | Done |

## Why

What people fix in an agent's work is lost, so the same mistake comes back.

## Acceptance criteria

- [x] An edit, undo, stop, answer or hand-back proposes a precedent, a step edit, an eval case or a rule to the right owner, once
- [x] The same correction 3 times proposes a rule
- [x] Nothing changes until a person accepts

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Correction events
- [x] Proposal routing
- [x] Evidence by id
- [x] Tests
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned. The full description is in [28-book-orchestrate-act.md](../../docs/28-book-orchestrate-act.md#the-twenty-features).

2026-11-29: built. `ask.CorrectionMeta`, `CorrectionTally`, `Stewards.correction` (an undo proposes an eval case, a stopped step's act a look at the step), `Edited` counting the words people take out with `AcceptEdited` at `POST /v1/me/work/ID/accept { text }` and proposing a `never_words` rule to the stewards on the third, a hand-back asking the stewards for a procedure or precedent, precedents from accepted items as before; `cell_docs` kind `correction`. Tested in TestAgentsThatActThroughARunningCell. Deviation: an undo's eval case goes to the person who undid it, and to the head's owner only when that owner is a person.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
