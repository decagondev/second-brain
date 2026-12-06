---
title: "SB-9401: A first-run guide"
summary: "The first time someone signs in, the Answer tab is an empty box, and nobody shows them what a cite is or that answers can be kept."
---

# SB-9401: A first-run guide

| Field | Value |
|---|---|
| Epic | [E94 Learn It in Minutes](README.md) |
| Wave / slice | W93 / S93.1 |
| Stories | US-94.1 |
| Manual | [`sb-ask(3)`](../../manual/sb-ask.3.md) |
| Laws | LAW-01, LAW-09 |
| Depends on | SB-1703, SB-3001, SB-6107 |
| Status | Done |

## Why

The first time someone signs in, the Answer tab is an empty box, and nobody shows them what a cite is or that answers can be kept.

## Acceptance criteria

- [x] Three steps on first sign-in (Ask, Check, Keep), each on the real element and done by doing it
- [x] Skip ends it for good across devices; Restart the guide is in Help; state via `GET|PUT /v1/me/onboarding`
- [x] Keyboard and screen-reader accessible; the axe check passes with the guide open

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] The guide state in `notify.Prefs`
- [x] The guide component
- [x] Web tests, including axe
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-03: proposed. The full description is in [35-learn-setup-sturdy.md](../../docs/35-learn-setup-sturdy.md#the-twenty-features).

2026-12-03: server built. `internal/core/onboard` (`State`, steps ask, check, keep, `GuideOf`), `notify.Prefs.Onboard`, `GET|PUT /v1/me/onboarding` (skip, restart, marks; ask and keep are derived from the person's traces and saved answers). Tested by `TestGuideAndChecklistThroughARunningCell`. The guide component and its axe test wait for the restyle to merge (the user's decision).

2026-12-06: web built on the restyle. `web/src/Learn.tsx` `FirstRunGuide` on the Answer tab: Ask, Check and Keep, each ticked by what the person did (an ask, a cite chip opened in the conversation, which sends `{ "done": "check" }`, a saved answer); Show me takes focus to the real element; Skip the guide; Restart the guide in Help. `learn.test.tsx` covers it with axe. No law changes.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
