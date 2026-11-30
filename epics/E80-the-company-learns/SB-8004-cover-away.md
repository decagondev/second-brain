---
title: "SB-8004: Cover while you're away"
summary: "When a holder is away, their agent's taps wait unanswered."
---

# SB-8004: Cover while you're away

| Field | Value |
|---|---|
| Epic | [E80 The Company Learns](README.md) |
| Wave / slice | W79 / S79.2 |
| Stories | US-80.2 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-cell(5)`](../../manual/sb-cell.5.md) |
| Laws | LAW-12, LAW-37, LAW-39 |
| Depends on | SB-4202, SB-5905, SB-7403 |
| Status | Open |

## Why

When a holder is away, their agent's taps wait unanswered.

## Acceptance criteria

- [ ] A holder names a delegate in advance who may open what they can for the role's space
- [ ] Out of office on the calendar sends the agent's taps to the delegate; grants stay as signed
- [ ] With no delegate the agent drafts only; the delegate's taps are on the signed record

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Out-of-office in the calendar adapters
- [ ] Delegate setting and tap routing
- [ ] Record lines
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [30-finish-know-learn.md](../../docs/30-finish-know-learn.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
