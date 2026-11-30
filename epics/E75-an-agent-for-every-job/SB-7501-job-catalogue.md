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
| Status | Open |

## Why

A role can name only one of twelve department heads, so most jobs in a department have no agent of their own.

## Acceptance criteria

- [ ] 36 bundled `job-NAME` agents, three for each department template, each with its prompt, tools and eval suite
- [ ] A generic `job` agent works from its role's responsibilities, procedures and precedents, never from a document it reads
- [ ] A role naming a job the release doesn't have is refused, and lint checks every job's prompt

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] 36 definitions in `agents.json` and prompts in `internal/core/prompts/set/job-NAME.md`
- [ ] The generic `job` prompt and its instruction from the role's documents
- [ ] `role.agent` accepts `job-NAME` and `job`
- [ ] `sb agents lint` rule for jobs
- [ ] Eval suites `agent-job-NAME`
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [29-jobs-reach-run.md](../../docs/29-jobs-reach-run.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
