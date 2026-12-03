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
| Status | Open |

## Why

A new member or steward doesn't know which of the many features to try first.

## Acceptance criteria

- [ ] A member's and a steward's checklist of three to six items, ordered by value
- [ ] Each item ticked from what the person did (traces, saved answers, preferences, review marks), never by hand
- [ ] `GET /v1/me/getting-started` says nothing about anyone else

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] The checklist service
- [ ] The checklist on the Answer tab
- [ ] Web and API tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-03: proposed. The full description is in [35-learn-setup-sturdy.md](../../docs/35-learn-setup-sturdy.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
