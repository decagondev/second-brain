---
title: "SB-7907: What the agents learn, written down"
summary: "What a person tells an agent mid-run stays in one item, so the next agent and person ask again."
---

# SB-7907: What the agents learn, written down

| Field | Value |
|---|---|
| Epic | [E79 Agents That Know the Company](README.md) |
| Wave / slice | W78 / S78.2 |
| Stories | US-79.2 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-approvals(7)`](../../manual/sb-approvals.7.md) |
| Laws | LAW-14, LAW-28, LAW-29 |
| Depends on | SB-7205, SB-7406, SB-1705, SB-3707 |
| Status | Open |

## Why

What a person tells an agent mid-run stays in one item, so the next agent and person ask again.

## Acceptance criteria

- [ ] An answer or correction seen twice in 30 days in a space is drafted as a note citing both items
- [ ] The space's steward publishes it; an agent never does, and an unpublished draft is never retrieved
- [ ] Once published, the next run cites it instead of asking

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Repeat detection by `Stewards.similar`
- [ ] Note draft with `asked_by` and `edited_by`
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [30-finish-know-learn.md](../../docs/30-finish-know-learn.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
