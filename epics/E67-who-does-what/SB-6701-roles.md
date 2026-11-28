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
| Status | Done |

## Why

The brain knows who owns documents, not who owns work, and nothing survives a person leaving.

## Acceptance criteria

- [x] A document with `type: role` front matter (name, holders, reports_to, space and responsibilities) becomes a role
- [x] `GET /v1/spaces/NAME/roles` and the space's home show the chart; who's who lists roles first, and "who owns payroll?" cites the role
- [x] A holder not in the directory is flagged, not shown

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] `ask.ParseRole` and the chart
- [x] Who's who and answers
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: planned.

2026-11-28: built. `ask.ParseRole` (`name`, else the file name; `holders`; `reports_to`), `Stewards.Roles` and `GET /v1/spaces/NAME/roles`: the chart nested by `reports_to`, holders checked as active people now with the unknown ones counted, responsibilities from the body's list for someone who can open it whole; web `RolesCard`. Tested in TestParseRole, TestNestRoles and TestWhoDoesWhatThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
