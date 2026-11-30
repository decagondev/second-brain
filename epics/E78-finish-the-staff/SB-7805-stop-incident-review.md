---
title: "SB-7805: Stop opens an incident review"
summary: "Stopping an agent leaves a note in a queue, where an incident needs a review with its facts."
---

# SB-7805: Stop opens an incident review

| Field | Value |
|---|---|
| Epic | [E78 Finish the Staff](README.md) |
| Wave / slice | W77 / S77.2 |
| Stories | US-78.2 |
| Manual | [`sb-kill-switches(7)`](../../manual/sb-kill-switches.7.md), [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-05, LAW-41 |
| Depends on | SB-7704, SB-4604 |
| Status | Open |

## Why

Stopping an agent leaves a note in a queue, where an incident needs a review with its facts.

## Acceptance criteria

- [ ] Stop this agent opens an incident-review draft in the agent's space, owned by who stopped it
- [ ] The draft lists the acts with receipts, what was undone and what couldn't be, with whom to tell
- [ ] The queue note links the draft

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Draft kind `review` from `StopReport`
- [ ] Link from the queue note
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [30-finish-know-learn.md](../../docs/30-finish-know-learn.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
