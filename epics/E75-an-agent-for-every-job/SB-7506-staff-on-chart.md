---
title: "SB-7506: The AI staff on the org chart"
summary: "The org chart shows people only, so nobody can see which agent does what for which role."
---

# SB-7506: The AI staff on the org chart

| Field | Value |
|---|---|
| Epic | [E75 An Agent for Every Job](README.md) |
| Wave / slice | W74 / S74.3 |
| Stories | US-75.3 |
| Manual | [`sb-departments(7)`](../../manual/sb-departments.7.md), [`sb-api(3)`](../../manual/sb-api.3.md), [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-28, LAW-35 |
| Depends on | SB-6701, SB-7306, SB-7502 |
| Status | Done |

## Why

The org chart shows people only, so nobody can see which agent does what for which role.

## Acceptance criteria

- [x] The chart shows each role's agent with the AI mark, its levels, status and owner
- [x] Whom an agent stands in for is shown only to operators and stewards
- [x] Who's who says what the agent does for a role, from coverage, and `GET /v1/spaces/NAME/roles` gains `agent`

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Chart entries for agents
- [x] Status (probation, working, covering, paused, retired)
- [x] Who's who answers with coverage
- [x] Web: the chart and the role page
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [29-jobs-reach-run.md](../../docs/29-jobs-reach-run.md#the-twenty-features).

2026-11-30: built. `ask.RoleAgent`, `roleAgent` (status working, probation, covering, paused, retired or not_working; levels capped on probation and cover; `stands_in` for stewards only; coverage counts), `RoleView.Agent`, `SpacePeople.Staff` and `StaffLine`; web: the agent's line on the chart with its AI mark. Tested in TestAnAgentForEveryJobThroughARunningCell and web/src/whodoes.test.tsx.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
