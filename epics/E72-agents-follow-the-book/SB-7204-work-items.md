---
title: "SB-7204: Work items"
summary: "Agent work has no unit with a state, an owner and a cost, so nobody can see what the agents are doing or what waits on them."
---

# SB-7204: Work items

| Field | Value |
|---|---|
| Epic | [E72 Agents That Follow the Book](README.md) |
| Wave / slice | W71 / S71.2 |
| Stories | US-72.2 |
| Manual | [`sb-spaces(7)`](../../manual/sb-spaces.7.md), [`sb-ask(3)`](../../manual/sb-ask.3.md), [`sb-api(3)`](../../manual/sb-api.3.md) |
| Laws | LAW-01, LAW-11, LAW-35 |
| Depends on | SB-4104, SB-5907, SB-6206, SB-6505, SB-7202 |
| Status | Done |

## Why

Agent work has no unit with a state, an owner and a cost, so nobody can see what the agents are doing or what waits on them.

## Acceptance criteria

- [x] Every trigger a head takes makes one work item with its source, head, state, who it waits on, due, cost and outcome
- [x] The space's home has a Work board and the inbox a lane for items waiting on the person
- [x] An item whose source the viewer can't open is counted, and every change is audited with ids only

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] `cell_docs` kind `work`
- [x] `GET /v1/spaces/NAME/work`, inbox lane
- [x] Web Work board on the space's home
- [x] Audit rows on each state change
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned. The full description is in [28-book-orchestrate-act.md](../../docs/28-book-orchestrate-act.md#the-twenty-features).

2026-11-29: built. `WorkItem`, `WorkStore` (memory, and Postgres `cell_docs` kinds `work` and `standin`), `TakeRequest` from a request, `TakeDraft` from a mail, service or ticket draft run as the head's person (`Cell.runDraft`, `RunTrigger`), audit `work_STATE`, `Stewards.Board` at `GET /v1/spaces/NAME/work`, `MyWork` at `GET /v1/me/work`, inbox kind `work`, web `WorkCard` on the space's home. Tested in TestAgentsFollowTheBookThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
