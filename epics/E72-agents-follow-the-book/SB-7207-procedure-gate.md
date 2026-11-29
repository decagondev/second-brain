---
title: "SB-7207: Each procedure passes before an agent runs it"
summary: "An agent could run a procedure nobody has ever tested it on."
---

# SB-7207: Each procedure passes before an agent runs it

| Field | Value |
|---|---|
| Epic | [E72 Agents That Follow the Book](README.md) |
| Wave / slice | W71 / S71.3 |
| Stories | US-72.3 |
| Manual | [`sb-evals(7)`](../../manual/sb-evals.7.md), [`sb-departments(7)`](../../manual/sb-departments.7.md) |
| Laws | LAW-06, LAW-14 |
| Depends on | SB-7202, SB-4401 |
| Status | Open |

## Why

An agent could run a procedure nobody has ever tested it on.

## Acceptance criteria

- [ ] A procedure with an `[agent]` step needs at least 5 eval cases and must pass them before agent runs start
- [ ] A new version or release that fails a case holds agent runs and tells the owner
- [ ] People's runs of a held procedure go on

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Eval cases of kind `procedure`, proposed from runs and precedents
- [ ] `state/evals/procedures/` holds
- [ ] Owner notice
- [ ] Tests
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned. The full description is in [28-book-orchestrate-act.md](../../docs/28-book-orchestrate-act.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
