---
title: "SB-9407: What's new"
summary: "After an update nobody learns what changed for them, so new features go unused."
---

# SB-9407: What's new

| Field | Value |
|---|---|
| Epic | [E94 Learn It in Minutes](README.md) |
| Wave / slice | W93 / S93.2 |
| Stories | US-94.2 |
| Manual | [`sb-release(7)`](../../manual/sb-release.7.md), [`sb-ask(3)`](../../manual/sb-ask.3.md) |
| Laws | LAW-09 |
| Depends on | SB-5106, SB-9405 |
| Status | Done |

## Why

After an update nobody learns what changed for them, so new features go unused.

## Acceptance criteria

- [x] Changelog lines carry an `audience:`; `GET /v1/whats-new` gives a person the lines for their roles
- [x] Features behind a rollout show only to people it's on for
- [x] Shown once per person, in Help and on the Answer tab

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] The changelog's audience field and its check
- [x] The endpoint and seen state
- [x] Web tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-03: proposed. The full description is in [35-learn-setup-sturdy.md](../../docs/35-learn-setup-sturdy.md#the-twenty-features).

2026-12-03: server built, narrowed: lines come from `internal/core/onboard/whatsnew.md` (embedded, one line per feature with an audience, a rollout feature and a manual anchor) rather than CHANGELOG.md, which is written for operators; `GET /v1/whats-new` gives a person the lines for their roles and the rollouts on for them, once (`State.News`). The web views wait for the restyle.

2026-12-06: web built. `WhatsNew` on the Answer tab until Got it; Help's More opens each line's section. The audience field lives in `internal/core/onboard/whatsnew.md` and its test, not in the changelog. `learn.test.tsx`. No law changes.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
