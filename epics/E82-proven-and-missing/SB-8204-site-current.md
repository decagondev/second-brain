---
title: "SB-8204: The docs site kept current"
summary: "The docs site hasn't been rebuilt since W73."
---

# SB-8204: The docs site kept current

| Field | Value |
|---|---|
| Epic | [E82 Proven, and What's Missing](README.md) |
| Wave / slice | W81 / S81.1 |
| Stories | US-82.1 |
| Manual | [`sb-release(7)`](../../manual/sb-release.7.md) |
| Laws | none |
| Depends on | — |
| Status | Done |

## Why

The docs site hasn't been rebuilt since W73.

## Acceptance criteria

- [x] The site is rebuilt from a commit outside the checkout, link-checked, and only `site/` committed
- [x] Every wave's last commit rebuilds it
- [x] `make docs` fails when the site is older than the newest built wave

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Rebuild
- [x] Staleness check in `make docs`
- [x] Runbook line
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: proposed. The full description is in [31-close-prove-team.md](../../docs/31-close-prove-team.md#the-twenty-features).

2026-11-30: built. The site rebuilt through W80 from a commit outside the checkout and committed alone (`b1d7fcd`); `tools/check/site_current.py` in `make docs` reads the committed `site/epics/README.html` through git and fails when a built wave other than the newest isn't shown built; `tools/site/build.py` fixed for wave names with an apostrophe.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
