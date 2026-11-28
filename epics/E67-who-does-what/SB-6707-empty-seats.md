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
| Status | Open |

## Why

When a role's only holder leaves, its work has nowhere to go.

## Acceptance criteria

- [ ] A role with no holder, including one whose last holder was deprovisioned, is marked vacant on the chart and the review list
- [ ] A vacant role's steps, obligations, metrics and questions go to the space's stewards
- [ ] The admin's week counts vacant roles

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Vacant roles
- [ ] Fall back to stewards
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: planned.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
