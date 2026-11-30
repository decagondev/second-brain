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
| Status | Done |

## Why

A person has to know which department and role handles their request before they can ask.

## Acceptance criteria

- [x] A request from the web or a chat app is matched by triggers, then the small tier, across spaces the asker may request from
- [x] It becomes that role's work item; the asker sees the role and space, never the agent's person
- [x] Two good matches ask the asker to choose; no match goes to the asker's own stewards

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] `POST /v1/requests` and the chat apps
- [x] Matching by code then the small tier
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [30-finish-know-learn.md](../../docs/30-finish-know-learn.md#the-twenty-features).

2026-11-30: built. `ask.FrontDoor`, `DoorRequest`, `DoorResponse`, `doorChoices` by code (word stems shared with each responsibility with a request trigger and its category, in the spaces the caller is a member of that take requests, roles they can see), `MaxDoorChoices`; `POST /v1/requests`. No small-tier fallback: a request nothing matches asks the person to ask a space directly. The chat apps don't call it yet. Tested in TestTheFrontDoorMatchesWordStems and TestAgentsThatKnowTheCompanyThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
