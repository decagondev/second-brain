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
| Status | Open |

## Why

Most panels render nothing when empty, so a new person can't tell a feature from an absent one.

## Acceptance criteria

- [ ] `web/src/Empty.tsx` with a registry of every view's sentence, action and manual anchor
- [ ] Every tab, panel and console section renders its empty state with no data
- [ ] `web/src/empty.test.tsx` fails on a blank render or a missing anchor

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] The component and registry
- [ ] Every view wired to it
- [ ] The test over every view
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-03: proposed. The full description is in [35-learn-setup-sturdy.md](../../docs/35-learn-setup-sturdy.md#the-twenty-features).

2026-12-03: web only; waits for the restyle to merge (the user's decision). The manual anchors it will link to are written (sb-ask(3) Getting started, What can I ask?, Help beside every screen).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
