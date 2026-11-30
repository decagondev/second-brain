---
title: "SB-7502: A job description it works from"
summary: "Nobody can see which parts of a job an agent does, which it only drafts, and which nothing covers."
---

# SB-7502: A job description it works from

| Field | Value |
|---|---|
| Epic | [E75 An Agent for Every Job](README.md) |
| Wave / slice | W74 / S74.1 |
| Stories | US-75.1 |
| Manual | [`sb-departments(7)`](../../manual/sb-departments.7.md), [`sb-space(5)`](../../manual/sb-space.5.md), [`sb-api(3)`](../../manual/sb-api.3.md) |
| Laws | LAW-14, LAW-29 |
| Depends on | SB-6701, SB-6703, SB-7207, SB-7501 |
| Status | Open |

## Why

Nobody can see which parts of a job an agent does, which it only drafts, and which nothing covers.

## Acceptance criteria

- [ ] Each responsibility of a role may name `procedure:`, `triggers:` and `always_person: true`
- [ ] Coverage (agent, draft, person) is computed by code and shown on the role's page and at `GET /v1/spaces/NAME/roles/ROLE/coverage`
- [ ] A responsibility with nothing written down is proposed once to the holder as a procedure draft

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Responsibility fields in role front matter
- [ ] Coverage computed from procedures and their gates
- [ ] `GET /v1/spaces/NAME/roles/ROLE/coverage` and the role page
- [ ] Gap proposal through the `sop-steps` path
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [29-jobs-reach-run.md](../../docs/29-jobs-reach-run.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
