---
title: "SB-8407: Cover and handover, finished"
summary: "A delegate is typed as an email, and a successor can't get the last holder's handover brief."
---

# SB-8407: Cover and handover, finished

| Field | Value |
|---|---|
| Epic | [E84 The Team on One Page](README.md) |
| Wave / slice | W83 / S83.2 |
| Stories | US-84.2 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-api(3)`](../../manual/sb-api.3.md) |
| Laws | LAW-12, LAW-30, LAW-35, LAW-37 |
| Depends on | SB-8004, SB-8101, SB-1707, SB-8105 |
| Status | Open |

## Why

A delegate is typed as an email, and a successor can't get the last holder's handover brief.

## Acceptance criteria

- [ ] `GET /v1/me/agents/SPACE/ROLE/delegates` lists, by name, the space's people who may open everything the role's agent can
- [ ] A new holder may ask the last holder for a handover brief; only with their yes does `brief_handover` cover the successor, once
- [ ] Declining sends nothing

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Delegate list
- [ ] Successor brief with consent
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [32-team-customers-drills.md](../../docs/32-team-customers-drills.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
