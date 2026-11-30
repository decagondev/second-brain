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
| Status | Done |

## Why

Nobody can see which parts of a job an agent does, which it only drafts, and which nothing covers.

## Acceptance criteria

- [x] Each responsibility of a role may name `procedure:`, `triggers:` and `always_person: true`
- [x] Coverage (agent, draft, person) is computed by code and shown on the role's page and at `GET /v1/spaces/NAME/roles/ROLE/coverage`
- [ ] A responsibility with nothing written down is proposed once to the holder as a procedure draft

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Responsibility fields in role front matter
- [x] Coverage computed from procedures and their gates
- [x] `GET /v1/spaces/NAME/roles/ROLE/coverage` and the role page
- [x] Gap proposal through the `sop-steps` path
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [29-jobs-reach-run.md](../../docs/29-jobs-reach-run.md#the-twenty-features).

2026-11-30: built. `ask.Responsibility`, `ParseResponsibility` (`[procedure: NAME]`, `[triggers: …]`, `[person]`), `Responsibilities`, `Stewards.Coverage` and `coverage`, `procName`, `GET /v1/spaces/NAME/roles/ROLE/coverage`; the chart shows responsibilities without their marks. Tested in TestResponsibilitiesReadTheirMarks and TestAnAgentForEveryJobThroughARunningCell. Not yet: a gap is shown as `gap` on the coverage but isn't proposed to the holder as a procedure draft.

2026-11-30: a gap is now proposed to the holder as a procedure draft (SB-7802).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
