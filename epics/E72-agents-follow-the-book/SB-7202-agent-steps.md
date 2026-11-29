---
title: "SB-7202: Procedures an agent runs"
summary: "A procedure step names a role and becomes an action item for a person; no step can be done by an agent, checked by code, or gated on a person in the middle."
---

# SB-7202: Procedures an agent runs

| Field | Value |
|---|---|
| Epic | [E72 Agents That Follow the Book](README.md) |
| Wave / slice | W71 / S71.1 |
| Stories | US-72.1 |
| Manual | [`sb-departments(7)`](../../manual/sb-departments.7.md), [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-09, LAW-14, LAW-29 |
| Depends on | SB-6703, SB-7201 |
| Status | Done |

## Why

A procedure step names a role and becomes an action item for a person; no step can be done by an agent, checked by code, or gated on a person in the middle.

## Acceptance criteria

- [x] A step may say `[agent]`, `[check: …]`, `[approve:ROLE]` or `[human]`
- [x] An agent run does its agent steps in order, each cited against that version, and stops at a person's step
- [x] A failed check stops the run and asks; a step output that cites nothing is refused

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Step markers in `ask.ParseProcedure`
- [x] `agent: true` runs and the bundled `procedure-step` prompt
- [x] Checks on each step's output
- [x] Eval suite `agent-procedure-step`
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned. The full description is in [28-book-orchestrate-act.md](../../docs/28-book-orchestrate-act.md#the-twenty-features).

2026-11-29: built. `[agent]`, `[human]`, `[approve:ROLE]`, `[check: …]` and `[sources: …]` in `ParseProcedure`, `Action.Agent/Human/Approve/Check/Sources/Output/Cites`, `Legwork.StartAgentRun` and `Stewards.advanceRun`, `StepEnded` from `DoneWith`, the bundled `procedure-step` agent and prompt, suite `agent-procedure-step`, `POST /v1/spaces/NAME/runs` `agent: true`. Tested in TestAgentStepMarkers and TestAgentsFollowTheBookThroughARunningCell. Deviation: the head's own definitions arrive with SB-7302, so a W71 role names any agent as its head; its steps run with `procedure-step` and its other drafts on the `ask` path.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
