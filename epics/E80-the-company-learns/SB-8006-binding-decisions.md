---
title: "SB-8006: Decisions that bind the staff"
summary: "An agent can act on a customer or vendor a recorded decision covers without seeing it."
---

# SB-8006: Decisions that bind the staff

| Field | Value |
|---|---|
| Epic | [E80 The Company Learns](README.md) |
| Wave / slice | W79 / S79.3 |
| Stories | US-80.3 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-approvals(7)`](../../manual/sb-approvals.7.md), [`sb-laws(7)`](../../manual/sb-laws.7.md) |
| Laws | LAW-14, LAW-39, LAW-43 (proposed) |
| Depends on | SB-3702, SB-7002, SB-4505, SB-7903 |
| Status | Open |

## Why

An agent can act on a customer or vendor a recorded decision covers without seeing it.

## Acceptance criteria

- [ ] A decision may name `subjects:`; an act whose targets or cites match one waits for a tap with the decision shown
- [ ] A draft touching a subject cites the decision
- [ ] A superseded decision stops binding

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] `subjects:` front matter
- [ ] Match on acts and drafts
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [30-finish-know-learn.md](../../docs/30-finish-know-learn.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
