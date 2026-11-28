---
title: "SB-6702: Ask a role"
summary: "Work goes to a name, so it's lost when the person changes."
---

# SB-6702: Ask a role

| Field | Value |
|---|---|
| Epic | [E67 Who Does What](README.md) |
| Wave / slice | W66 / S66.1 |
| Stories | US-67.1 |
| Manual | [`sb-ask(3)`](../../manual/sb-ask.3.md), [`sb-departments(7)`](../../manual/sb-departments.7.md) |
| Laws | LAW-01, LAW-12 |
| Depends on | SB-6701, SB-2502, SB-5207 |
| Status | Open |

## Why

Work goes to a name, so it's lost when the person changes.

## Acceptance criteria

- [ ] `@role:NAME`, a request's `to_role`, a wait's `role` and `owner: role:NAME` resolve to the role's holders when they're needed
- [ ] A role with several holders gets one shared item, claimed as a steward question is
- [ ] A role the asker's space can't see can't be addressed

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Role resolution
- [ ] `@role:` in the ask box and requests
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: planned.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
