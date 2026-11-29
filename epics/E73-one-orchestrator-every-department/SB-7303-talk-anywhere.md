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
| Status | Open |

## Why

An operator who lives in chat has to open the web app to give the orchestrator work or to see how it is going.

## Acceptance criteria

- [ ] `@chief` in the ask box, a chat DM and an MCP tool reach the orchestrator for the same people
- [ ] Questions about work under way are answered by code from work items and their cited results
- [ ] An instruction in chat gives a plan and a link; nothing runs until Run in the web app

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] `@chief` in the ask box
- [ ] Slack, Teams and Mattermost DMs
- [ ] MCP tool `orchestrator`
- [ ] Tests
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned. The full description is in [28-book-orchestrate-act.md](../../docs/28-book-orchestrate-act.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
