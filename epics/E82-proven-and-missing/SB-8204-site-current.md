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
| Status | Open |

## Why

The docs site hasn't been rebuilt since W73.

## Acceptance criteria

- [ ] The site is rebuilt from a commit outside the checkout, link-checked, and only `site/` committed
- [ ] Every wave's last commit rebuilds it
- [ ] `make docs` fails when the site is older than the newest built wave

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Rebuild
- [ ] Staleness check in `make docs`
- [ ] Runbook line
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: proposed. The full description is in [31-close-prove-team.md](../../docs/31-close-prove-team.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
