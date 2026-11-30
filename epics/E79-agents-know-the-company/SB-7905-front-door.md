---
title: "SB-7905: One front door"
summary: "A person has to know which department and role handles their request before they can ask."
---

# SB-7905: One front door

| Field | Value |
|---|---|
| Epic | [E79 Agents That Know the Company](README.md) |
| Wave / slice | W78 / S78.2 |
| Stories | US-79.2 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-space(5)`](../../manual/sb-space.5.md), [`sb-api(3)`](../../manual/sb-api.3.md) |
| Laws | LAW-31, LAW-35, LAW-37 |
| Depends on | SB-7502, SB-4104, SB-7506 |
| Status | Open |

## Why

A person has to know which department and role handles their request before they can ask.

## Acceptance criteria

- [ ] A request from the web or a chat app is matched by triggers, then the small tier, across spaces the asker may request from
- [ ] It becomes that role's work item; the asker sees the role and space, never the agent's person
- [ ] Two good matches ask the asker to choose; no match goes to the asker's own stewards

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] `POST /v1/requests` and the chat apps
- [ ] Matching by code then the small tier
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [30-finish-know-learn.md](../../docs/30-finish-know-learn.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
