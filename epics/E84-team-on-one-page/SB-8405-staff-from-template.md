---
title: "SB-8405: Staff a department from its template"
summary: "Staffing a department takes the roles a steward names, not a department template."
---

# SB-8405: Staff a department from its template

| Field | Value |
|---|---|
| Epic | [E84 The Team on One Page](README.md) |
| Wave / slice | W83 / S83.2 |
| Stories | US-84.2 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-departments(7)`](../../manual/sb-departments.7.md) |
| Laws | LAW-37, LAW-39 |
| Depends on | SB-8305, SB-7106, SB-7501 |
| Status | Done |

## Why

Staffing a department takes the roles a steward names, not a department template.

## Acceptance criteria

- [x] A batch hire starts from a department template, its roles and jobs prefilled
- [x] The steward takes out what they don't want; one decision decides the rest, each agent checked on its own

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Template to batch
- [x] Web prefill
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [32-team-customers-drills.md](../../docs/32-team-customers-drills.md#the-twenty-features).

2026-12-02: built. `TemplateBatchOf` at `GET /v1/spaces/NAME/hires/template` (each role naming no agent matched by `wordShare` to one of the template's jobs, a job to one role); web Start from the department template in `HiresCard`, with checkboxes, then `POST …/hires/batch`. Tested in TestTheTeamOnOnePageThroughARunningCell and web `onepage.test.tsx`.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
