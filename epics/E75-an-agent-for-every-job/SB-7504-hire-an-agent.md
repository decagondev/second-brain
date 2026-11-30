---
title: "SB-7504: Hire an agent"
summary: "Putting an agent on a role is a setting that nobody decides or answers for."
---

# SB-7504: Hire an agent

| Field | Value |
|---|---|
| Epic | [E75 An Agent for Every Job](README.md) |
| Wave / slice | W74 / S74.2 |
| Stories | US-75.2 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-departments(7)`](../../manual/sb-departments.7.md), [`sb-approvals(7)`](../../manual/sb-approvals.7.md) |
| Laws | LAW-14, LAW-37, LAW-39 |
| Depends on | SB-7001, SB-7002, SB-7307, SB-7207, SB-4402 |
| Status | Done |

## Why

Putting an agent on a role is a setting that nobody decides or answers for.

## Acceptance criteria

- [x] Putting or changing a role's agent is a proposal decided by the space's `agents` decider
- [x] Code checks a rehearsal at 80% or more, gated procedures, the holder's consent and a named owner, and a failing checklist can't be decided yes
- [x] A hired agent starts on 4 weeks' probation at level 0, recorded on its signed record

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Proposal kind `hire` and its checklist
- [x] Probation state and level reset
- [x] Signed record lines for the decision and probation
- [x] Web: the hire checklist on the proposal
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [29-jobs-reach-run.md](../../docs/29-jobs-reach-run.md#the-twenty-features).

2026-11-30: built. `ask.Hire`, `HireCheck`, `ProposeHire`, `hireChecks` (rehearsal at `MinHireRate`, procedures gated, consent or cover, owner), `DecideHire` by `decidesAgents` (the `agents` decision right, else a steward), `HiresOf`, `hiredFor`, `onProbation` in `LevelOf`; `WorkStore.PutHire/Hires` (memory and Postgres `cell_docs` kind `hire`); `POST /v1/spaces/NAME/roles/ROLE/hire`, `GET /v1/spaces/NAME/hires`, `POST /v1/spaces/NAME/hires/ID/decide`; a job agent rehearses before it is hired (`Rehearse` with `headOf` unhired). The heads keep working without a hiring, as in W72. Tested in TestHireChecksAndProbation and TestAnAgentForEveryJobThroughARunningCell.

2026-11-30: the hiring is on the agent's signed record (SB-7602).

2026-11-30: heads are hired too, after a 30-day window (SB-7801).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
