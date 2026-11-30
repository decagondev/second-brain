---
title: "SB-7503: Heads route to their team"
summary: "A head does every job in its department itself, even when a job agent built for that work is there."
---

# SB-7503: Heads route to their team

| Field | Value |
|---|---|
| Epic | [E75 An Agent for Every Job](README.md) |
| Wave / slice | W74 / S74.1 |
| Stories | US-75.1 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-departments(7)`](../../manual/sb-departments.7.md), [`sb-laws(7)`](../../manual/sb-laws.7.md) |
| Laws | LAW-31, LAW-37, LAW-38 (amended) |
| Depends on | SB-7302, SB-7304, SB-7501 |
| Status | Open |

## Why

A head does every job in its department itself, even when a job agent built for that work is there.

## Acceptance criteria

- [ ] A head routes an item to the job agent whose responsibility triggers match, in its space or a team below, keeping the item's chain
- [ ] A job agent never routes, hands off or delegates; trying is refused and asks its person
- [ ] The control room and the orchestrator's report show three-level chains

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Routing step in head triage
- [ ] Chain checks for three levels
- [ ] Refusal and question for a job agent's attempt to delegate
- [ ] LAW-38 law test amended in `laws/law38.go`; `make proofs` if the approvals model changes
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [29-jobs-reach-run.md](../../docs/29-jobs-reach-run.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
