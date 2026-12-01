---
title: "SB-8201: Hire to start with hired agents"
summary: "The hire-to-start cell test runs with heads, not job agents hired through a proposal."
---

# SB-8201: Hire to start with hired agents

| Field | Value |
|---|---|
| Epic | [E82 Proven, and What's Missing](README.md) |
| Wave / slice | W81 / S81.1 |
| Stories | US-82.1 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-31, LAW-37, LAW-38, LAW-39 |
| Depends on | SB-7806, SB-7504, SB-7902 |
| Status | Done |

## Why

The hire-to-start cell test runs with heads, not job agents hired through a proposal.

## Acceptance criteria

- [x] The cell test hires three job agents through pack, check and decision, on probation at level 0
- [x] The procedure runs through People, IT and Finance as each agent's person
- [x] A fixture calendar replaces the copied stewards in the delegate test

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Hiring in the cell test
- [x] Fixture calendar
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: proposed. The full description is in [31-close-prove-team.md](../../docs/31-close-prove-team.md#the-twenty-features).

2026-12-01: built. TestHireToStartWithHiredAgentsThroughARunningCell hires job-onboarding, job-helpdesk and job-accounts-payable in People, IT and Finance through their whole proposals (a request each head does first and a steward answers, a rehearsal, the induction pack, a passing knowledge check and the decider's yes), then runs hire to start with each step as its hired agent's person, on probation; with IT's agent taken off its role, its step is its holder's. The delegate test keeps setting away on a copy of the stewards: the calendar adapters' out-of-office events are tested on their own (SB-8202).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
