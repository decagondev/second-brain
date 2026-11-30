---
title: "E75 An Agent for Every Job"
summary: "Every role in the company can have its own agent, put there by a named person's decision, working as the person it stands in for, visible on the chart with its work."
---

# E75: An Agent for Every Job

> Every role in the company can have its own agent, put there by a named person's decision, working as the person it stands in for, visible on the chart with its work.

**Waves:** W74 · **Tickets:** 7 · **Stories:** 3

Planned 2026-11-30 after W73, with the user. The concept is in [29-jobs-reach-run.md](../../docs/29-jobs-reach-run.md). Every ticket keeps to the rules there: no new service the cell must run, no new store, no new third-party Go module, at most one setting a feature, no new page, nothing widens what anyone sees, a person approves every write one by one or through a grant they signed, the tree only narrows, agents are definitions in the release bundle, stored results are checked when read, every long run has a ceiling, the AI label never comes off by itself, a rhythm only drafts and stops with its subject, lent access lasts one run and travels with its result, a label never drops, a model call stays in its region, a new vendor is an adapter against a recorded fake, a business record is a document whose number is computed by code, an agent stands in for one person and never reaches past them, a rule is checked by code before anything leaves, delegation is three levels and visible, everything an agent did can be stopped and undone together, and a tool acts only as it was declared.

## User stories

- **US-75.1**: As a *steward*, a *head* or a *role holder*, I want a catalogue of job agents, each working from its role's own job description, with heads routing work to them, so that every job in a department has an agent that knows its procedures and limits. Delivered by SB-7501, SB-7502, SB-7503.
- **US-75.2**: As a *decider* or a *manager*, I want hiring an agent to be a decision with a rehearsal and probation, and cover for an empty seat, so that an agent is put on a role by someone accountable, and work doesn't stop when a seat is vacant. Delivered by SB-7504, SB-7505.
- **US-75.3**: As *everyone*, a *role holder* or an *operator*, I want the AI staff on the org chart and each agent's workload, so that I can see which agent does what and when it falls behind. Delivered by SB-7506, SB-7507.

## Slices

| Slice | Name | Delivers | Tickets |
|---|---|---|---|
| S74.1 | Job agents | The job catalogue, A job description it works from, Heads route to their team | SB-7501, SB-7502, SB-7503 |
| S74.2 | Hiring and seats | Hire an agent, Cover an empty seat | SB-7504, SB-7505 |
| S74.3 | The staff you can see | The AI staff on the org chart, Workload | SB-7506, SB-7507 |

## Exit gate

- [ ] Each of the 36 job agents and the generic `job` agent passes lint and its eval suite
- [ ] A job agent works only as its role's consenting holder or the manager covering its seat, and never routes or delegates (LAW-37 and the amended LAW-38 green)
- [ ] No role gets an agent without a decided proposal, and every hire starts at level 0 on probation
- [ ] Every law test still green; no new store, service or Go module

## Tickets

| Ticket | Wave / slice | Title | Laws |
|---|---|---|---|
| [SB-7501](SB-7501-job-catalogue.md) | W74 / S74.1 | The job catalogue | LAW-06, LAW-09, LAW-37 |
| [SB-7502](SB-7502-job-description.md) | W74 / S74.1 | A job description it works from | LAW-14, LAW-29 |
| [SB-7503](SB-7503-heads-route.md) | W74 / S74.1 | Heads route to their team | LAW-31, LAW-37, LAW-38 (amended) |
| [SB-7504](SB-7504-hire-an-agent.md) | W74 / S74.2 | Hire an agent | LAW-14, LAW-37, LAW-39 |
| [SB-7505](SB-7505-cover-a-seat.md) | W74 / S74.2 | Cover an empty seat | LAW-12, LAW-37, LAW-39 |
| [SB-7506](SB-7506-staff-on-chart.md) | W74 / S74.3 | The AI staff on the org chart | LAW-28, LAW-35 |
| [SB-7507](SB-7507-workload.md) | W74 / S74.3 | Workload | LAW-10, LAW-35 |

## Decisions for the user

Waiting on the user ([29-jobs-reach-run.md](../../docs/29-jobs-reach-run.md#decisions-for-the-user)); the tickets assume every recommended option.
