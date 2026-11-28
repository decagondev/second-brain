---
title: "SB-6705: A role changes hands"
summary: "A new holder starts a role with nothing, and the old holder's open work stays with them."
---

# SB-6705: A role changes hands

| Field | Value |
|---|---|
| Epic | [E67 Who Does What](README.md) |
| Wave / slice | W66 / S66.2 |
| Stories | US-67.2 |
| Manual | [`sb-departments(7)`](../../manual/sb-departments.7.md) |
| Laws | LAW-12, LAW-30 |
| Depends on | SB-6701, SB-1707 |
| Status | Done |

## Why

A new holder starts a role with nothing, and the old holder's open work stays with them.

## Acceptance criteria

- [x] When a role's holders change, the new holders get a drafted handover brief for the role
- [x] **Move open items** reassigns the role's runs, requests and obligations once the steward confirms
- [x] The brief holds nothing from the old holder's own questions or memory

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Role handover brief
- [x] Move open items
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: planned.

2026-11-28: built. The business tick keeps each role's active holders under `state/business`; on a change `Stewards.HandOver` drafts a brief by code in each new holder's own queue and offers the stewards `POST /v1/spaces/NAME/handovers/ID/move` (`MoveRoleWork`), which moves the role's open steps; the new holder is told (notify kind `business`).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
