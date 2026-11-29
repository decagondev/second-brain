---
title: "SB-7302: A head for every department"
summary: "Department agents answer questions; none takes a department's work, picks its procedure and does it."
---

# SB-7302: A head for every department

| Field | Value |
|---|---|
| Epic | [E73 One Orchestrator, Every Department](README.md) |
| Wave / slice | W72 / S72.1 |
| Stories | US-73.1 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-departments(7)`](../../manual/sb-departments.7.md) |
| Laws | LAW-06, LAW-09, LAW-37 |
| Depends on | SB-4001 to SB-4003, SB-7202 |
| Status | Done |

## Why

Department agents answer questions; none takes a department's work, picks its procedure and does it.

## Acceptance criteria

- [x] Twelve `head-NAME` definitions, one for each template, with a prompt, an eval suite and the drafted actions they may propose
- [x] A head triages by code: a matching procedure, then a precedent, then a plan and a question
- [x] Lint requires each head's prompt to say rules are checked by code and to ask when unsure

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] 12 definitions in `agents.json` and prompts
- [x] Triage in code
- [x] Lint rule
- [x] 12 eval suites `agent-head-NAME`
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned. The full description is in [28-book-orchestrate-act.md](../../docs/28-book-orchestrate-act.md#the-twenty-features).

2026-11-29: built. Twelve `head-NAME` definitions, prompts and suites `agent-head-NAME`, `ask.Heads`, `Agent.headDept` (a space of its own template), the Cedar permit, triage by code in `Stewards.workOn` (a procedure whose `triggers:` match, `TriggerMatches`, else a precedent, else ask), `lintHead` in `sb agents lint`. Tested in TestHeadTriggers and TestOneOrchestratorThroughARunningCell. Deviation: a procedure that matches but hasn't passed its gate is passed over, not failed.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
