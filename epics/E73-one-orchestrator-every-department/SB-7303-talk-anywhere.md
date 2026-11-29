---
title: "SB-7303: Talk to it anywhere"
summary: "An operator who lives in chat has to open the web app to give the orchestrator work or to see how it is going."
---

# SB-7303: Talk to it anywhere

| Field | Value |
|---|---|
| Epic | [E73 One Orchestrator, Every Department](README.md) |
| Wave / slice | W72 / S72.1 |
| Stories | US-73.1 |
| Manual | [`sb-ask(3)`](../../manual/sb-ask.3.md), [`sb-api(3)`](../../manual/sb-api.3.md) |
| Laws | LAW-01, LAW-14, LAW-26 |
| Depends on | SB-7301, SB-5801, SB-4306 |
| Status | Done |

## Why

An operator who lives in chat has to open the web app to give the orchestrator work or to see how it is going.

## Acceptance criteria

- [x] `@chief` in the ask box, a chat DM and an MCP tool reach the orchestrator for the same people
- [x] Questions about work under way are answered by code from work items and their cited results
- [x] An instruction in chat gives a plan and a link; nothing runs until Run in the web app

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] `@chief` in the ask box
- [x] Slack, Teams and Mattermost DMs
- [x] MCP tool `orchestrator`
- [x] Tests
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned. The full description is in [28-book-orchestrate-act.md](../../docs/28-book-orchestrate-act.md#the-twenty-features).

2026-11-29: built. `Legwork.Talk` (what waits on me, and a status by topic, by code; anything else plans), `POST /v1/orchestrator`, `@chief` in the ask box, `slackapp.ChiefText` and `App.TalkToChief` for Slack, Mattermost and Teams direct messages, the MCP tool `orchestrator` (family `research`). Tested in TestTalkToChiefInADirectMessage and TestOneOrchestratorThroughARunningCell. Deviation: a direct message reaches the orchestrator when it starts with `@chief`, as the ask box does.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
