---
title: "SB-7903: Every act cites what it relied on"
summary: "A receipt says what an agent did, but not which step, rule, precedent or decision it did it from."
---

# SB-7903: Every act cites what it relied on

| Field | Value |
|---|---|
| Epic | [E79 Agents That Know the Company](README.md) |
| Wave / slice | W78 / S78.1 |
| Stories | US-79.1 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-citations(7)`](../../manual/sb-citations.7.md), [`sb-laws(7)`](../../manual/sb-laws.7.md) |
| Laws | LAW-14, LAW-26, LAW-39, LAW-43 (proposed) |
| Depends on | SB-7403, SB-7202, SB-7201 |
| Status | Open |

## Why

A receipt says what an agent did, but not which step, rule, precedent or decision it did it from.

## Acceptance criteria

- [ ] Every act carries `relied_on`, filled by code from the run and from the agent's checked cites
- [ ] Receipts show the cites, checked again as the reader; cites the reader can't open are counted
- [ ] An act with no cite never runs within a grant and waits for a tap

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] `AgentAct.ReliedOn` and the receipt
- [ ] Grant check
- [ ] LAW-43 law test `laws/law43.go` and its self-test
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [30-finish-know-learn.md](../../docs/30-finish-know-learn.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
