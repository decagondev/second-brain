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
| Status | Open |

## Why

What people fix in an agent's work is lost, so the same mistake comes back.

## Acceptance criteria

- [ ] An edit, undo, stop, answer or hand-back proposes a precedent, a step edit, an eval case or a rule to the right owner, once
- [ ] The same correction 3 times proposes a rule
- [ ] Nothing changes until a person accepts

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Correction events
- [ ] Proposal routing
- [ ] Evidence by id
- [ ] Tests
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned. The full description is in [28-book-orchestrate-act.md](../../docs/28-book-orchestrate-act.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
