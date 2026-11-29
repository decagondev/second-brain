---
title: "SB-7405: The first things agents may do"
summary: "Heads have nothing they can do even once a person trusts them."
---

# SB-7405: The first things agents may do

| Field | Value |
|---|---|
| Epic | [E74 Agents That Act](README.md) |
| Wave / slice | W73 / S73.2 |
| Stories | US-74.2 |
| Manual | [`sb-actions(3)`](../../manual/sb-actions.3.md), [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-connector(3)`](../../manual/sb-connector.3.md) |
| Laws | LAW-04, LAW-05, LAW-15 |
| Depends on | SB-7401, SB-5304, SB-6207, SB-5907 |
| Status | In review |

## Why

Heads have nothing they can do even once a person trusts them.

## Acceptance criteria

- [x] `note-reply`, `step-tick`, `step-assign`, `linear-issue`, `jira-issue`, `chat-post` and `calendar-hold` run on the tool bus against recorded fakes, each with an undo
- [x] `mail-send` from a shared mailbox is always one tap
- [x] A tool not in the registry is `EPERM`; CRM writes stay out

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Tool registry entries
- [x] Adapters against recorded fakes
- [x] Undo for each
- [x] `make proofs` and `make crosscheck`
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned. The full description is in [28-book-orchestrate-act.md](../../docs/28-book-orchestrate-act.md#the-twenty-features).

2026-11-29: built. `ask.AgentTools` (with each tool's undo and most level), `ports.ActTool`, the cell's own `note-reply`, `step-tick` and `step-assign` (`Stewards.InternalTools`), recorded fakes for `linear-issue`, `jira-issue`, `chat-post`, `calendar-hold` and `mail-send` (`internal/adapters/agenttools/recorded`, `Cell.agentTools`), `ErrNotInRegistry` as `EPERM`, `TapAct` at `POST /v1/me/acts/ID/do` on exactly the payload's hash (LAW-15), `POST /v1/me/work/ID/act`. Tested in TestAgentsThatActThroughARunningCell. In review: the vendors' tools run against recorded fakes; each needs a real account to replace its fake.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
