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
| Status | Open |

## Why

Agent work has no unit with a state, an owner and a cost, so nobody can see what the agents are doing or what waits on them.

## Acceptance criteria

- [ ] Every trigger a head takes makes one work item with its source, head, state, who it waits on, due, cost and outcome
- [ ] The space's home has a Work board and the inbox a lane for items waiting on the person
- [ ] An item whose source the viewer can't open is counted, and every change is audited with ids only

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] `cell_docs` kind `work`
- [ ] `GET /v1/spaces/NAME/work`, inbox lane
- [ ] Web Work board on the space's home
- [ ] Audit rows on each state change
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned. The full description is in [28-book-orchestrate-act.md](../../docs/28-book-orchestrate-act.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
