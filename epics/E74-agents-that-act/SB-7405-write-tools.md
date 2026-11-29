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
| Status | Open |

## Why

Heads have nothing they can do even once a person trusts them.

## Acceptance criteria

- [ ] `note-reply`, `step-tick`, `step-assign`, `linear-issue`, `jira-issue`, `chat-post` and `calendar-hold` run on the tool bus against recorded fakes, each with an undo
- [ ] `mail-send` from a shared mailbox is always one tap
- [ ] A tool not in the registry is `EPERM`; CRM writes stay out

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Tool registry entries
- [ ] Adapters against recorded fakes
- [ ] Undo for each
- [ ] `make proofs` and `make crosscheck`
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned. The full description is in [28-book-orchestrate-act.md](../../docs/28-book-orchestrate-act.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
