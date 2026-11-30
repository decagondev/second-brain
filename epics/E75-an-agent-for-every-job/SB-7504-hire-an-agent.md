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
| Status | Open |

## Why

Putting an agent on a role is a setting that nobody decides or answers for.

## Acceptance criteria

- [ ] Putting or changing a role's agent is a proposal decided by the space's `agents` decider
- [ ] Code checks a rehearsal at 80% or more, gated procedures, the holder's consent and a named owner, and a failing checklist can't be decided yes
- [ ] A hired agent starts on 4 weeks' probation at level 0, recorded on its signed record

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Proposal kind `hire` and its checklist
- [ ] Probation state and level reset
- [ ] Signed record lines for the decision and probation
- [ ] Web: the hire checklist on the proposal
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [29-jobs-reach-run.md](../../docs/29-jobs-reach-run.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
