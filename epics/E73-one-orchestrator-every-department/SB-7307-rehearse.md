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
| Status | Done |

## Why

Nobody can see how a head would have handled real work before trusting it with any.

## Acceptance criteria

- [x] A rehearsal replays the last 30 days of a space's work through its head as shadow runs, as the holder, sending nothing
- [x] Code compares each with what people did and keeps counts, ids and an agreement rate
- [x] A viewer sees text only if they can open every cite

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] `POST /v1/spaces/NAME/heads/rehearse`
- [x] Comparison by code
- [x] Rehearsal record
- [x] Tests
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned. The full description is in [28-book-orchestrate-act.md](../../docs/28-book-orchestrate-act.md#the-twenty-features).

2026-11-29: built. `Stewards.Rehearse` at `POST /v1/spaces/NAME/heads/rehearse` as shadow runs (`withShadow`, nothing kept), verdicts by code (`agree`, `differ`, `ask`, `blocked` with the rules checked silently), `Rehearsal` kept as `cell_docs` kind `rehearsal`, `GET /v1/spaces/NAME/heads/rehearsals`. Tested in TestOneOrchestratorThroughARunningCell. Deviation: it replays the requests people answered (up to 50); tickets, mail, service requests and runs aren't replayed yet, and a shadow run keeps no trace, so no cost is recorded.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
