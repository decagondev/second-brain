---
title: "SB-7806: Hire to start, end to end"
summary: "No running-cell test proves a procedure across departments, so SB-7703's acceptance is still open."
---

# SB-7806: Hire to start, end to end

| Field | Value |
|---|---|
| Epic | [E78 Finish the Staff](README.md) |
| Wave / slice | W77 / S77.2 |
| Stories | US-78.2 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-evals(7)`](../../manual/sb-evals.7.md) |
| Laws | LAW-31, LAW-37, LAW-38 |
| Depends on | SB-7703, SB-7207 |
| Status | Open |

## Why

No running-cell test proves a procedure across departments, so SB-7703's acceptance is still open.

## Acceptance criteria

- [ ] A `hire-to-start` fixture with People, IT and Finance steps, each with five gate cases
- [ ] A cell test runs it end to end, each step as its role's person, seeing only what it can open
- [ ] A step whose role has no working agent becomes an action item

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Fixture procedure and gate cases in `evals/fixtures/branch`
- [ ] Cell test
- [ ] Close SB-7703's open acceptance
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [30-finish-know-learn.md](../../docs/30-finish-know-learn.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
