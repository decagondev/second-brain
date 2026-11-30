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
| Status | Open |

## Why

A new holder's briefing doesn't attach the last holder's handover, drafts don't cite binding decisions, and the control room doesn't count acts held by stale sources.

## Acceptance criteria

- [ ] The briefing attaches the last holder's handover brief, drafted if they agree
- [ ] Drafts touching a binding decision's subjects cite it
- [ ] The control room counts acts held by stale sources

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Handover in the briefing
- [ ] Binding decisions cited in drafts
- [ ] Control room count
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: proposed. The full description is in [31-close-prove-team.md](../../docs/31-close-prove-team.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
