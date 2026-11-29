---
title: "SB-7106: Set up in an afternoon"
summary: "A new space starts empty: every part of the operating system is a document someone has to write first."
---

# SB-7106: Set up in an afternoon

| Field | Value |
|---|---|
| Epic | [E71 Prove It Runs](README.md) |
| Wave / slice | W70 / S70.2 |
| Stories | US-71.2 |
| Manual | [`sb-departments(7)`](../../manual/sb-departments.7.md) |
| Laws | LAW-28, LAW-29 |
| Depends on | SB-3906, SB-6801, SB-4202 |
| Status | Done |

## Why

A new space starts empty: every part of the operating system is a document someone has to write first.

## Acceptance criteria

- [x] A space's home lists the parts it doesn't have yet
- [x] **Draft it** drafts a starter from what the stewards can open, marked as AI-written
- [x] Nothing is set up until a steward publishes

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] The missing parts
- [x] Starter drafts
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned.

2026-11-29: built. `Stewards.Setup` and `DraftSetup` (plan, metrics, meeting, roles, procedures, obligations, decision rights) by code, kind `setup`, marked as the brain's; `GET /v1/spaces/NAME/setup`, `POST /v1/spaces/NAME/setup/PART`; web `SetupCard`. Deviation: the meeting day comes from when the space's transcripts were first seen, not from a calendar, and is a setting for an admin. Tested in TestProveItRunsThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
