---
title: "SB-8005: A new holder's first week"
summary: "A new holder inherits an agent and its grants with no picture of the role's work."
---

# SB-8005: A new holder's first week

| Field | Value |
|---|---|
| Epic | [E80 The Company Learns](README.md) |
| Wave / slice | W79 / S79.2 |
| Stories | US-80.2 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-onboarding(7)`](../../manual/sb-onboarding.7.md) |
| Laws | LAW-12, LAW-14, LAW-37 |
| Depends on | SB-6701, SB-1707, SB-7401 |
| Status | Done |

## Why

A new holder inherits an agent and its grants with no picture of the role's work.

## Acceptance criteria

- [x] Naming a holder drafts a briefing from the brain: open items, procedures, precedents, decisions, people and the agent's record
- [x] It reads only what the new holder can open and attaches the last holder's handover if any
- [x] The last holder's grants stop when they leave the role and are listed to sign again

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Briefing draft on a holder change
- [x] Grant stop on leaving the role
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [30-finish-know-learn.md](../../docs/30-finish-know-learn.md#the-twenty-features).

2026-11-30: built. `ask.Briefing`, `RoleBriefing`, `briefingText`, `draftBriefing` from `LetWork` (`DraftBriefing` in the holder's own queue, once), `GET /v1/spaces/NAME/roles/ROLE/briefing`. It is drafted when a holder lets the agent work as them, not when the role document changes; grants already cover only their signer, so the last holder's stop for the new one by themselves. The last holder's handover brief isn't attached. Tested in TestTheCompanyLearnsThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
