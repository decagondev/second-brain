---
title: "SB-7307: Rehearse before you hand over"
summary: "Nobody can see how a head would have handled real work before trusting it with any."
---

# SB-7307: Rehearse before you hand over

| Field | Value |
|---|---|
| Epic | [E73 One Orchestrator, Every Department](README.md) |
| Wave / slice | W72 / S72.2 |
| Stories | US-73.2 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-api(3)`](../../manual/sb-api.3.md) |
| Laws | LAW-01, LAW-29, LAW-31 |
| Depends on | SB-4704, SB-7302 |
| Status | Open |

## Why

Nobody can see how a head would have handled real work before trusting it with any.

## Acceptance criteria

- [ ] A rehearsal replays the last 30 days of a space's work through its head as shadow runs, as the holder, sending nothing
- [ ] Code compares each with what people did and keeps counts, ids and an agreement rate
- [ ] A viewer sees text only if they can open every cite

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] `POST /v1/spaces/NAME/heads/rehearse`
- [ ] Comparison by code
- [ ] Rehearsal record
- [ ] Tests
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned. The full description is in [28-book-orchestrate-act.md](../../docs/28-book-orchestrate-act.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
