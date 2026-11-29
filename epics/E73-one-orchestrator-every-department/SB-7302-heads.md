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
| Status | Open |

## Why

Department agents answer questions; none takes a department's work, picks its procedure and does it.

## Acceptance criteria

- [ ] Twelve `head-NAME` definitions, one for each template, with a prompt, an eval suite and the drafted actions they may propose
- [ ] A head triages by code: a matching procedure, then a precedent, then a plan and a question
- [ ] Lint requires each head's prompt to say rules are checked by code and to ask when unsure

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] 12 definitions in `agents.json` and prompts
- [ ] Triage in code
- [ ] Lint rule
- [ ] 12 eval suites `agent-head-NAME`
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned. The full description is in [28-book-orchestrate-act.md](../../docs/28-book-orchestrate-act.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
