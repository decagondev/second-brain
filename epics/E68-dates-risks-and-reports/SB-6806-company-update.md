---
title: "SB-6806: The update to everyone"
summary: "A leader turns a review into a company update by hand, and can easily include what not everyone may see."
---

# SB-6806: The update to everyone

| Field | Value |
|---|---|
| Epic | [E68 Dates, Risks and Reports](README.md) |
| Wave / slice | W67 / S67.2 |
| Stories | US-68.2 |
| Manual | [`sb-departments(7)`](../../manual/sb-departments.7.md) |
| Laws | LAW-01, LAW-24, LAW-32 |
| Depends on | SB-6805, SB-5804, SB-5304 |
| Status | Done |

## Why

A leader turns a review into a company update by hand, and can easily include what not everyone may see.

## Acceptance criteria

- [x] **Draft an update for everyone** from a published review drafts an update for the space's whole audience
- [x] A line citing anything not every member can open is left out and counted; confidential content never goes to a chat channel
- [x] Nothing is posted by the brain

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Audience check per line
- [x] Draft and publish
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: planned.

2026-11-28: built. `Stewards.DraftUpdate` and `POST /v1/spaces/NAME/questions/ID/update` on a published review: each line kept only when every member (at most 1000) can open all its documents, checked as each of them; the rest counted in `left_out`; draft kind `company-update` under `notes/NAME/updates/`; web `UpdateForEveryone`.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
