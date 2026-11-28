---
title: "SB-6701: Roles and the accountability chart"
summary: "The brain knows who owns documents, not who owns work, and nothing survives a person leaving."
---

# SB-6701: Roles and the accountability chart

| Field | Value |
|---|---|
| Epic | [E67 Who Does What](README.md) |
| Wave / slice | W66 / S66.1 |
| Stories | US-67.1 |
| Manual | [`sb-departments(7)`](../../manual/sb-departments.7.md), [`sb-api(3)`](../../manual/sb-api.3.md) |
| Laws | LAW-01, LAW-12, LAW-24 |
| Depends on | SB-3906 |
| Status | Open |

## Why

The brain knows who owns documents, not who owns work, and nothing survives a person leaving.

## Acceptance criteria

- [ ] A document with `type: role` front matter (name, holders, reports_to, space and responsibilities) becomes a role
- [ ] `GET /v1/spaces/NAME/roles` and the space's home show the chart; who's who lists roles first, and "who owns payroll?" cites the role
- [ ] A holder not in the directory is flagged, not shown

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] `ask.ParseRole` and the chart
- [ ] Who's who and answers
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: planned.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
