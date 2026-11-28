---
title: "SB-6707: Empty seats"
summary: "When a role's only holder leaves, its work has nowhere to go."
---

# SB-6707: Empty seats

| Field | Value |
|---|---|
| Epic | [E67 Who Does What](README.md) |
| Wave / slice | W66 / S66.2 |
| Stories | US-67.2 |
| Manual | [`sb-departments(7)`](../../manual/sb-departments.7.md), [`sb-identity(7)`](../../manual/sb-identity.7.md) |
| Laws | LAW-12, LAW-15 |
| Depends on | SB-6701, SB-5006 |
| Status | Done |

## Why

When a role's only holder leaves, its work has nowhere to go.

## Acceptance criteria

- [x] A role with no holder, including one whose last holder was deprovisioned, is marked vacant on the chart and the review list
- [x] A vacant role's steps, obligations, metrics and questions go to the space's stewards
- [x] The admin's week counts vacant roles

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Vacant roles
- [x] Fall back to stewards
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: planned.

2026-11-28: built. A role with no active holder is `vacant` on the chart (live, so a deprovisioned holder leaves it at once), its stewards are told once as it becomes vacant, its steps go to the first steward, and the admin's week counts vacant roles (`Cell.vacantRoles`).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
