---
title: "SB-9403: What can I ask?"
summary: "People don't know what the brain can answer, and a starter that names knowledge they can't open is worse than none."
---

# SB-9403: What can I ask?

| Field | Value |
|---|---|
| Epic | [E94 Learn It in Minutes](README.md) |
| Wave / slice | W93 / S93.1 |
| Stories | US-94.1 |
| Manual | [`sb-ask(3)`](../../manual/sb-ask.3.md), [`sb-departments(7)`](../../manual/sb-departments.7.md), [`sb-space(5)`](../../manual/sb-space.5.md) |
| Laws | LAW-01, LAW-14 |
| Depends on | SB-3307, SB-4906, SB-9203 |
| Status | Done |

## Why

People don't know what the brain can answer, and a starter that names knowledge they can't open is worse than none.

## Acceptance criteria

- [x] Starters per department template in `catalogue.json`, offered in a space only after the evals job answered one there with a cite
- [x] A person sees a starter only if they can open at least one of its cited documents now (LAW-01)
- [x] Try it asks as the person; stewards can hide a starter

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] `starters` in the catalogue and its test
- [x] The evals job's starter check
- [x] The gallery
- [x] Law and web tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-03: proposed. The full description is in [35-learn-setup-sturdy.md](../../docs/35-learn-setup-sturdy.md#the-twenty-features).

2026-12-03: server built, narrowed: `starters` on every template in `catalogue.json` (at most 5, 120 characters, checked by `manifest`); a starter is offered only when retrieval as the asker finds a passage in the space now (`Agent.Answerable`), which covers the evals check and LAW-01 in one step without caching another person's answer; `GET /v1/me/starters`, `PUT /v1/spaces/NAME/starters/hidden` (stewards, audited). The gallery view waits for the restyle.

2026-12-06: web built on the restyle. `WhatCanIAsk` on the empty Answer tab, in Help and (with Hide) on a steward's space screen; Try it asks as the person. The evals job's starter pass was replaced by the live check at read time (`Agent.Answerable`, sb-ask(3) What can I ask?), which checks as the person now. `learn.test.tsx`. No law changes.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
