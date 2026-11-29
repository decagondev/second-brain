---
title: "E72 Agents That Follow the Book"
summary: "Every agent works from the company's own procedures, keeps its rules by code, stands in for a named person, and asks that person when it should."
---

# E72: Agents That Follow the Book

> Every agent works from the company's own procedures, keeps its rules by code, stands in for a named person, and asks that person when it should.

**Waves:** W71 · **Tickets:** 7 · **Stories:** 3

Planned 2026-11-29 after W70, with the user. The concept is in [28-book-orchestrate-act.md](../../docs/28-book-orchestrate-act.md). Every ticket keeps to the rules there: no new service the cell must run, no new store, no new third-party Go module, at most one setting a feature, no new page, nothing widens what anyone sees, a person approves every write one by one or through a grant they signed, the tree only narrows, agents are definitions in the release bundle, stored results are checked when read, every long run has a ceiling, the AI label never comes off by itself, a rhythm only drafts and stops with its subject, lent access lasts one run and travels with its result, a label never drops, a model call stays in its region, a new vendor is an adapter against a recorded fake, a business record is a document whose number is computed by code, an agent stands in for one person and never reaches past them, a rule is checked by code before anything leaves, and delegation is two levels and visible.

## User stories

- **US-72.1**: As an *admin* or an *owner*, I want company rules checked by code and procedures an agent can run step by step, so that agents keep the rules and follow the book. Delivered by SB-7201, SB-7202.
- **US-72.2**: As a *steward* or a *role holder*, I want a head agent that works as me, work items I can see, and a question to me when it is stuck, so that the work moves without me and I step in only when I should. Delivered by SB-7203, SB-7204, SB-7205.
- **US-72.3**: As an *owner*, I want precedents from accepted work and a gate each procedure passes, so that agents do it the way we did it last time, and only once they've shown they can. Delivered by SB-7206, SB-7207.

## Slices

| Slice | Name | Delivers | Tickets |
|---|---|---|---|
| S71.1 | Rules and procedures | Rules agents can't break, Procedures an agent runs | SB-7201, SB-7202 |
| S71.2 | Heads and their work | A head for a role, Work items, Ask a person mid-run | SB-7203, SB-7204, SB-7205 |
| S71.3 | Precedents and the gate | How we did it last time, Each procedure passes before an agent runs it | SB-7206, SB-7207 |

## Exit gate

- [x] Every agent output is checked against the company's rules by code before it reaches anyone, and a check that can't run blocks (LAW-40 green)
- [x] A head reads only what its consenting holder can open, and stops within 10 seconds when they leave or withdraw (LAW-37 green)
- [x] An agent run stops at every person's step and question, and goes on from its checkpoint
- [x] Every law test still green; no new store, service or Go module

## Tickets

| Ticket | Wave / slice | Title | Laws |
|---|---|---|---|
| [SB-7201](SB-7201-rules.md) | W71 / S71.1 | Rules agents can't break | LAW-03, LAW-14, LAW-40 (proposed) |
| [SB-7202](SB-7202-agent-steps.md) | W71 / S71.1 | Procedures an agent runs | LAW-09, LAW-14, LAW-29 |
| [SB-7203](SB-7203-stand-in.md) | W71 / S71.2 | A head for a role | LAW-12, LAW-31, LAW-37 (proposed) |
| [SB-7204](SB-7204-work-items.md) | W71 / S71.2 | Work items | LAW-01, LAW-11, LAW-35 |
| [SB-7205](SB-7205-ask-mid-run.md) | W71 / S71.2 | Ask a person mid-run | LAW-09, LAW-12, LAW-29 |
| [SB-7206](SB-7206-precedents.md) | W71 / S71.3 | How we did it last time | LAW-01, LAW-14, LAW-28 |
| [SB-7207](SB-7207-procedure-gate.md) | W71 / S71.3 | Each procedure passes before an agent runs it | LAW-06, LAW-14 |

## Decisions for the user

Approved by the user on 2026-11-29 ([28-book-orchestrate-act.md](../../docs/28-book-orchestrate-act.md#decisions-for-the-user)), every recommended decision.
