---
title: "E86 Drill the Company"
summary: "The company finds out where its AI staff breaks before it breaks: drills run bad weeks through the staff in a sealed copy, every big change is replayed over last month's work first, and each role's demand is forecast against its hands."
---

# E86: Drill the Company

> The company finds out where its AI staff breaks before it breaks: drills run bad weeks through the staff in a sealed copy, every big change is replayed over last month's work first, and each role's demand is forecast against its hands.

**Waves:** W85 · **Tickets:** 6 · **Stories:** 2

Planned 2026-12-02 after W82, with the user. The concept is in [32-team-customers-drills.md](../../docs/32-team-customers-drills.md). Every ticket keeps to the rules there and in earlier waves: no new service the cell must run, no new store, no new third-party Go module, an agent stands in for one person and never reaches past them, a person approves every write one by one or through a grant they signed, every act shows what it relied on, the staff's numbers count roles and agents, never a person, customer words come only from knowledge cleared for customers, and a drill never leaves its sandbox.

## User stories

- **US-86.1**: As an *operator*, a *head's holder* or a *steward*, I want drills that run a bad week through the staff in a sealed copy and show who covers whom, so that I find where the staff breaks before it does. Delivered by SB-8601, SB-8602, SB-8603.
- **US-86.2**: As a *decider*, a *steward* or an *operator*, I want a change replayed over last month, demand forecast for each role and a drill each quarter, so that I change and grow the staff on evidence. Delivered by SB-8604, SB-8605, SB-8606.

## Slices

| Slice | Name | Delivers | Tickets |
|---|---|---|---|
| S85.1 | Drills | A drill, Drills from what went wrong, Who covers whom | SB-8601, SB-8602, SB-8603 |
| S85.2 | Plan ahead | Replay a change, Demand ahead, A drill rhythm and its scorecard | SB-8604, SB-8605, SB-8606 |

## Exit gate

- [x] A drill runs sealed: every write tool refused and nothing kept but its record (LAW-46 green)
- [x] Every role shows its cover, and one where an absence stops work is flagged and checked by a drill
- [x] A reorg and a staffing batch can't be decided without their replay; demand ahead shows its inputs
- [x] Every law test still green; no new store, service or Go module

## Tickets

| Ticket | Wave / slice | Title | Laws |
|---|---|---|---|
| [SB-8601](SB-8601-drill.md) | W85 / S85.1 | A drill | LAW-29, LAW-35, LAW-44 (proposed), LAW-46 (proposed) |
| [SB-8602](SB-8602-drills-from-wrong.md) | W85 / S85.1 | Drills from what went wrong | LAW-14, LAW-29 |
| [SB-8603](SB-8603-who-covers.md) | W85 / S85.1 | Who covers whom | LAW-35, LAW-44 (proposed) |
| [SB-8604](SB-8604-replay-change.md) | W85 / S85.2 | Replay a change | LAW-14, LAW-35, LAW-46 (proposed) |
| [SB-8605](SB-8605-demand-ahead.md) | W85 / S85.2 | Demand ahead | LAW-14, LAW-35, LAW-44 (proposed) |
| [SB-8606](SB-8606-drill-rhythm.md) | W85 / S85.2 | A drill rhythm and its scorecard | LAW-29, LAW-35, LAW-44 (proposed), LAW-46 (proposed) |

## Decisions for the user

Approved by the user on 2026-12-02 ([32-team-customers-drills.md](../../docs/32-team-customers-drills.md#decisions-for-the-user)), every recommended decision.
