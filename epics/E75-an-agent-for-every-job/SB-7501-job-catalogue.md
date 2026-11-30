---
title: "SB-7501: The job catalogue"
summary: "A role can name only one of twelve department heads, so most jobs in a department have no agent of their own."
---

# SB-7501: The job catalogue

| Field | Value |
|---|---|
| Epic | [E75 An Agent for Every Job](README.md) |
| Wave / slice | W74 / S74.1 |
| Stories | US-75.1 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-departments(7)`](../../manual/sb-departments.7.md), [`sb-evals(7)`](../../manual/sb-evals.7.md) |
| Laws | LAW-06, LAW-09, LAW-37 |
| Depends on | SB-7302, SB-7203, SB-4403 |
| Status | Done |

## Why

A role can name only one of twelve department heads, so most jobs in a department have no agent of their own.

## Acceptance criteria

- [x] 36 bundled `job-NAME` agents, three for each department template, each with its prompt, tools and eval suite
- [x] A generic `job` agent works from its role's responsibilities, procedures and precedents, never from a document it reads
- [x] A role naming a job the release doesn't have is refused, and lint checks every job's prompt

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] 36 definitions in `agents.json` and prompts in `internal/core/prompts/set/job-NAME.md`
- [x] The generic `job` prompt and its instruction from the role's documents
- [x] `role.agent` accepts `job-NAME` and `job`
- [x] `sb agents lint` rule for jobs
- [x] Eval suites `agent-job-NAME`
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [29-jobs-reach-run.md](../../docs/29-jobs-reach-run.md#the-twenty-features).

2026-11-30: built. `ask.JobCatalog`, `Jobs`, `AgentJob`, `IsJob`, `IsStaff`, `JobOf`, `Agent.staffDept` and `agentAllowed`; 36 `job-NAME` definitions and the generic `job` in `agents.json` (owners `group:TEMPLATE-jobs`), prompts `internal/core/prompts/set/job-*.md`, suites `evals/suites/agent-job-*.yaml` in `evals/gate.yaml`; `JobBrief` gives the generic agent its role's job description (at most `MaxJobBrief`); `lintHead` checks jobs' prompts too, and what is always a person's; base.cedar permits `job-*` and `job`. A role naming an agent the release doesn't have never works (`headOf`). Tested in TestJobCatalogIsThreeForEveryTemplate, `sb agents lint` and TestAnAgentForEveryJobThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
