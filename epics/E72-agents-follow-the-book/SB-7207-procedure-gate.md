---
title: "SB-7207: Each procedure passes before an agent runs it"
summary: "An agent could run a procedure nobody has ever tested it on."
---

# SB-7207: Each procedure passes before an agent runs it

| Field | Value |
|---|---|
| Epic | [E72 Agents That Follow the Book](README.md) |
| Wave / slice | W71 / S71.3 |
| Stories | US-72.3 |
| Manual | [`sb-evals(7)`](../../manual/sb-evals.7.md), [`sb-departments(7)`](../../manual/sb-departments.7.md) |
| Laws | LAW-06, LAW-14 |
| Depends on | SB-7202, SB-4401 |
| Status | Done |

## Why

An agent could run a procedure nobody has ever tested it on.

## Acceptance criteria

- [x] A procedure with an `[agent]` step needs at least 5 eval cases and must pass them before agent runs start
- [x] A new version or release that fails a case holds agent runs and tells the owner
- [x] People's runs of a held procedure go on

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Eval cases of kind `procedure`, proposed from runs and precedents
- [x] `state/evals/procedures/` holds
- [x] Owner notice
- [x] Tests
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned. The full description is in [28-book-orchestrate-act.md](../../docs/28-book-orchestrate-act.md#the-twenty-features).

2026-11-29: built. `EvalCase.Procedure/Step`, `ProcedureCases`, `GateOpen`, `MinProcedureCases` 5, `Stewards.AddProcedureCase` at `POST /v1/spaces/NAME/evals` `{ procedure, step, expect }`, `procedureCases` from an accepted run, `Cell.runProcedureCases` in the evals job writing `state/evals/procedures.json`, `Cell.procedureGate`, the owner told once a version (`Cell.book`). Procedure cases never hold a release. Tested in TestProcedureGate and TestAgentsFollowTheBookThroughARunningCell. Deviation: an accepted run's steps become cases at once, since accepting it is the person's review.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
