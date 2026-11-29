---
title: "SB-7005: Tell the people it affects"
summary: "The people a decision affects aren't told."
---

# SB-7005: Tell the people it affects

| Field | Value |
|---|---|
| Epic | [E70 Decide and Change](README.md) |
| Wave / slice | W69 / S69.2 |
| Stories | US-70.2 |
| Manual | [`sb-departments(7)`](../../manual/sb-departments.7.md) |
| Laws | LAW-01, LAW-15 |
| Depends on | SB-4103, SB-7001 |
| Status | Done |

## Why

The people a decision affects aren't told.

## Acceptance criteria

- [x] A decision or policy's `informs:` gets each a notice with **Got it**
- [x] The decider sees who has and hasn't, by count for more than 20 people
- [x] Only people who can open it are told; the others are counted

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] `informs:`
- [x] Acknowledgements
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned.

2026-11-29: built. `informs:` (roles, `space:NAME`, emails), `Stewards.InformDecisions` once a version, `GotIt` as a `PolicyRead`, `Stewards.Informed`, `GET /v1/spaces/NAME/informed`, `POST /v1/me/proposals/ID/got-it`. Tested in TestDecideAndChangeThroughARunningCell and decide.test.tsx.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
