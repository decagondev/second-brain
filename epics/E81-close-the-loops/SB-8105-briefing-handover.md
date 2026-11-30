---
title: "SB-8105: The briefing carries the handover"
summary: "A new holder's briefing doesn't attach the last holder's handover, drafts don't cite binding decisions, and the control room doesn't count acts held by stale sources."
---

# SB-8105: The briefing carries the handover

| Field | Value |
|---|---|
| Epic | [E81 Close the Loops](README.md) |
| Wave / slice | W80 / S80.2 |
| Stories | US-81.2 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-12, LAW-14, LAW-30, LAW-37 |
| Depends on | SB-8005, SB-1707, SB-8006, SB-7904 |
| Status | Done |

## Why

A new holder's briefing doesn't attach the last holder's handover, drafts don't cite binding decisions, and the control room doesn't count acts held by stale sources.

## Acceptance criteria

- [x] The briefing attaches the last holder's handover brief, drafted if they agree
- [x] Drafts touching a binding decision's subjects cite it
- [x] The control room counts acts held by stale sources

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Handover in the briefing
- [x] Binding decisions cited in drafts
- [x] Control room count
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: proposed. The full description is in [31-close-prove-team.md](../../docs/31-close-prove-team.md#the-twenty-features).

2026-11-30: built. `lastHandover` from the space's last `RoleHandover` for the role, `Agent.ownedOpenable`, `Briefing.LastHolders/Handover/HandoverHidden` and its text; `bindingDecisions` on a work item's draft; `HeadRow.HeldStale` (`staleIn`). The handover is the last holder's documents the new holder can open, by code: a model-written handover brief is guarded by `brief_handover`, which doesn't cover a successor, so the briefing says how to ask for one. Tested in TestCloseTheLoopsThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
