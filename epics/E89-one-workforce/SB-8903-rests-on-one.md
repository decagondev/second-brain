---
title: "SB-8903: Knowledge that rests on one person"
summary: "Nobody sees which roles' knowledge would leave with one person."
---

# SB-8903: Knowledge that rests on one person

| Field | Value |
|---|---|
| Epic | [E89 One Workforce](README.md) |
| Wave / slice | W88 / S88.1 |
| Stories | US-89.1 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-14, LAW-35, LAW-44 |
| Depends on | SB-8206, SB-8601, SB-5204 |
| Status | Done |

## Why

Nobody sees which roles' knowledge would leave with one person.

## Acceptance criteria

- [x] For each role, the duties, procedures and answers whose every source, edit and reply is its holder's
- [x] The role is flagged with its items and capture and a drill are proposed
- [x] It counts roles; the holder sees their own list; nobody is ranked

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Finding by code
- [x] Flags and proposals
- [x] Holder's own view
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-twenty-features).

2026-12-02: built. `RestsOnOne` at `GET /v1/spaces/NAME/knowledge-risk` (`KnowledgeRisk`, `RoleRisk`, `DutyRisk`): each duty's best document by its words, resting when none covers it or its owner, asker and editor are only the holders; flagged at half; items for the holders and stewards only. Tested in TestOneWorkforceThroughARunningCell and web `workforce.test.tsx`.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
