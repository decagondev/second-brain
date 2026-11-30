---
title: "SB-7906: Ask another department's agent"
summary: "A job agent that needs another department's knowledge has to stop and ask its person."
---

# SB-7906: Ask another department's agent

| Field | Value |
|---|---|
| Epic | [E79 Agents That Know the Company](README.md) |
| Wave / slice | W78 / S78.2 |
| Stories | US-79.2 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-departments(7)`](../../manual/sb-departments.7.md), [`sb-space(5)`](../../manual/sb-space.5.md) |
| Laws | LAW-27, LAW-37, LAW-38 |
| Depends on | SB-4501, SB-7503 |
| Status | Open |

## Why

A job agent that needs another department's knowledge has to stop and ask its person.

## Acceptance criteria

- [ ] A job agent may ask another department's head or job agent a read-only question as its own person, with cites
- [ ] It is never an act or a handoff, the consulted agent can't consult further, and an item has at most 2
- [ ] sb-space(5) `consult: false` turns it off for a department's agents

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] `Request.Consult` from a job agent
- [ ] Limits and the space setting
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [30-finish-know-learn.md](../../docs/30-finish-know-learn.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
