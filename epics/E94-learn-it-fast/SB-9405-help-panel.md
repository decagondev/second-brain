---
title: "SB-9405: Help beside every screen"
summary: "The manual lives on the docs site, away from the screen where the question comes up."
---

# SB-9405: Help beside every screen

| Field | Value |
|---|---|
| Epic | [E94 Learn It in Minutes](README.md) |
| Wave / slice | W93 / S93.2 |
| Stories | US-94.2 |
| Manual | [`sb-ask(3)`](../../manual/sb-ask.3.md), [`sb-release(7)`](../../manual/sb-release.7.md) |
| Laws | LAW-09 |
| Depends on | SB-9404, SB-2403 |
| Status | Done |

## Why

The manual lives on the docs site, away from the screen where the question comes up.

## Acceptance criteria

- [x] `?` and a Help button open the current view's manual section, a search over the manual, the shortcuts and Restart the guide
- [x] The release's own manual is built into the web bundle, so help works offline and under the CSP
- [x] Admin-only pages are shown to admins only

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] The manual bundled at build (`tools/site/build.py`)
- [x] The help panel
- [x] Web tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-03: proposed. The full description is in [35-learn-setup-sturdy.md](../../docs/35-learn-setup-sturdy.md#the-twenty-features).

2026-12-03: the manual is embedded in the release (`manual.Pages`) and the panel's ask is served (`POST /v1/manual/ask`); the panel itself waits for the restyle.

2026-12-06: built. `web/src/Help.tsx`: `?` or the Help button opens a side panel with the view's section, a search over the manual, the shortcuts, What can I ask?, Ask about Second Brain (`POST /v1/manual/ask`), Restart the guide and a link to `/status`. The manual is bundled by Vite (`import.meta.glob` over `manual/sb-*.md`, one lazy chunk per page) rather than by `tools/site/build.py`, so help works offline and matches the release. Operators' pages show only in the console (`admin`). `learn.test.tsx`. No law changes.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
