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
| Status | Open |

## Why

A procedure step names a role and becomes an action item for a person; no step can be done by an agent, checked by code, or gated on a person in the middle.

## Acceptance criteria

- [ ] A step may say `[agent]`, `[check: …]`, `[approve:ROLE]` or `[human]`
- [ ] An agent run does its agent steps in order, each cited against that version, and stops at a person's step
- [ ] A failed check stops the run and asks; a step output that cites nothing is refused

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Step markers in `ask.ParseProcedure`
- [ ] `agent: true` runs and the bundled `procedure-step` prompt
- [ ] Checks on each step's output
- [ ] Eval suite `agent-procedure-step`
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned. The full description is in [28-book-orchestrate-act.md](../../docs/28-book-orchestrate-act.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
