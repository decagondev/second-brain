---
title: "SB-8207: How ready each role is"
summary: "Nothing shows, role by role, whether the knowledge is there for an agent to do the job."
---

# SB-8207: How ready each role is

| Field | Value |
|---|---|
| Epic | [E82 Proven, and What's Missing](README.md) |
| Wave / slice | W81 / S81.2 |
| Stories | US-82.2 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-api(3)`](../../manual/sb-api.3.md) |
| Laws | LAW-14, LAW-35, LAW-44 (proposed) |
| Depends on | SB-7502, SB-7207, SB-7902, SB-8205 |
| Status | Open |

## Why

Nothing shows, role by role, whether the knowledge is there for an agent to do the job.

## Acceptance criteria

- [ ] Each role shows covered duties, gated procedures, fresh sources, gaps and its agent's last check, with evidence
- [ ] It's on the org chart and the staffing list, and at `GET /v1/spaces/NAME/roles/ROLE/readiness`
- [ ] It measures the role, never its holder

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Readiness by code
- [ ] Org chart and staffing
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: proposed. The full description is in [31-close-prove-team.md](../../docs/31-close-prove-team.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
