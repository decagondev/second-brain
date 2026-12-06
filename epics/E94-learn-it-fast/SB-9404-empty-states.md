---
title: "SB-9404: Empty states that teach"
summary: "Most panels render nothing when empty, so a new person can't tell a feature from an absent one."
---

# SB-9404: Empty states that teach

| Field | Value |
|---|---|
| Epic | [E94 Learn It in Minutes](README.md) |
| Wave / slice | W93 / S93.1 |
| Stories | US-94.1 |
| Manual | [`sb-ask(3)`](../../manual/sb-ask.3.md), [`sb-admin(3)`](../../manual/sb-admin.3.md) |
| Laws | none new |
| Depends on | SB-9405 |
| Status | Done |

## Why

Most panels render nothing when empty, so a new person can't tell a feature from an absent one.

## Acceptance criteria

- [x] `web/src/Empty.tsx` with a registry of every view's sentence, action and manual anchor
- [x] Every tab, panel and console section renders its empty state with no data
- [x] `web/src/empty.test.tsx` fails on a blank render or a missing anchor

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] The component and registry
- [x] Every view wired to it
- [x] The test over every view
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-03: proposed. The full description is in [35-learn-setup-sturdy.md](../../docs/35-learn-setup-sturdy.md#the-twenty-features).

2026-12-03: web only; waits for the restyle to merge (the user's decision). The manual anchors it will link to are written (sb-ask(3) Getting started, What can I ask?, Help beside every screen).

2026-12-06: built. `web/src/Empty.tsx` holds every view's sentence, action and manual anchor; the Answer tab, Documents, Saved, Legwork, the questions to stewards, Handover, a steward's queue and the console's setup checklist render it. `empty.test.tsx` fails on a blank render or an anchor the manual doesn't have. sb-ask(3) Getting started has the paragraph. No law changes.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
