---
title: "SB-9402: Getting started, by role"
summary: "A new member or steward doesn't know which of the many features to try first."
---

# SB-9402: Getting started, by role

| Field | Value |
|---|---|
| Epic | [E94 Learn It in Minutes](README.md) |
| Wave / slice | W93 / S93.1 |
| Stories | US-94.1 |
| Manual | [`sb-ask(3)`](../../manual/sb-ask.3.md) |
| Laws | LAW-09 |
| Depends on | SB-9401, SB-3307, SB-2501 |
| Status | Done |

## Why

A new member or steward doesn't know which of the many features to try first.

## Acceptance criteria

- [x] A member's and a steward's checklist of three to six items, ordered by value
- [x] Each item ticked from what the person did (traces, saved answers, preferences, review marks), never by hand
- [x] `GET /v1/me/getting-started` says nothing about anyone else

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] The checklist service
- [x] The checklist on the Answer tab
- [x] Web and API tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-03: proposed. The full description is in [35-learn-setup-sturdy.md](../../docs/35-learn-setup-sturdy.md#the-twenty-features).

2026-12-03: server built. `onboard.ChecklistOf` gives a member four items (plus chat and an AI tool when the cell has them) and a steward four more, each ticked from traces, saved answers, preferences, start-here, suggested questions and queue replies; `GET /v1/me/getting-started` reads only the caller's own records. The checklist on the Answer tab waits for the restyle.

2026-12-06: web built on the restyle. `GettingStarted` on the empty Answer tab, the items in the person's language, How opens the item's manual section in Help, Hide this list. `learn.test.tsx`. No law changes.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
