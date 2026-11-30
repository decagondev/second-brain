---
title: "SB-8103: The front door everywhere"
summary: "A request nothing matches asks the person to ask a space directly, and the chat apps don't use the front door."
---

# SB-8103: The front door everywhere

| Field | Value |
|---|---|
| Epic | [E81 Close the Loops](README.md) |
| Wave / slice | W80 / S80.1 |
| Stories | US-81.1 |
| Manual | [`sb-api(3)`](../../manual/sb-api.3.md), [`sb-cell(5)`](../../manual/sb-cell.5.md) |
| Laws | LAW-31, LAW-35, LAW-37 |
| Depends on | SB-7905, SB-1704, SB-2005, SB-5904 |
| Status | Done |

## Why

A request nothing matches asks the person to ask a space directly, and the chat apps don't use the front door.

## Acceptance criteria

- [x] A small-tier second pass picks a role, with its reason, when word stems don't match
- [x] A request nothing matches becomes a question to the asker's own stewards
- [x] Slack, Mattermost and Teams send direct-message requests through the front door and show the role or the choice

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Small-tier pass
- [x] Stewards fallback
- [x] Chat app wiring for Slack, Mattermost and Teams
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: proposed. The full description is in [31-close-prove-team.md](../../docs/31-close-prove-team.md#the-twenty-features).

2026-11-30: built. `doorByModel` with the `front-door` prompt (only a listed `Rn`), `doorChoices(all)`, `ownSpace`, `doorToStewards`, `DoorResponse.By/Stewards/Question`; `DoorText`, `DoorReply`, `slackapp.Door`, `App.SendRequest` in the Slack, Mattermost and Teams handlers, wired to the stewards. Tested in TestTheSmallTierChoosesOnlyAListedRole, TestTheFrontDoorInChat and TestCloseTheLoopsThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
