---
title: "E79 Agents That Know the Company"
summary: "Every agent is shown to know its job from the company's own knowledge before it starts, says what it relied on for every act, slows down when that knowledge goes stale, and helps the brain learn what it didn't know."
---

# E79: Agents That Know the Company

> Every agent is shown to know its job from the company's own knowledge before it starts, says what it relied on for every act, slows down when that knowledge goes stale, and helps the brain learn what it didn't know.

**Waves:** W78 · **Tickets:** 7 · **Stories:** 2

Proposed 2026-11-30 after W76, waiting on the user. The concept is in [30-finish-know-learn.md](../../docs/30-finish-know-learn.md). Every ticket keeps to the rules there: no new service the cell must run, no new store, no new third-party Go module, at most one setting a feature, no new page, nothing widens what anyone sees, a person approves every write one by one or through a grant they signed, the tree only narrows, agents are definitions in the release bundle, stored results are checked when read, every long run has a ceiling, the AI label never comes off by itself, a rhythm only drafts and stops with its subject, lent access lasts one run and travels with its result, a label never drops, a model call stays in its region, a new vendor is an adapter against a recorded fake, a business record is a document whose number is computed by code, an agent stands in for one person and never reaches past them, a rule is checked by code before anything leaves, delegation is three levels and visible, everything an agent did can be stopped and undone together, a tool acts only as it was declared, and every act shows what it relied on.

## User stories

- **US-79.1**: As a *decider* or a *role holder*, I want an induction pack from the brain, a knowledge check and cites on every act, so that I trust an agent because it showed it knows the job and says why it acted. Delivered by SB-7901, SB-7902, SB-7903.
- **US-79.2**: As *everyone*, a *job agent's person* or a *steward*, I want stale sources to slow agents down, one front door, consults across departments and what agents learn written down, so that the agents use the brain's knowledge well and the brain learns from their work. Delivered by SB-7904, SB-7905, SB-7906, SB-7907.

## Slices

| Slice | Name | Delivers | Tickets |
|---|---|---|---|
| S78.1 | Ready for the job | An induction pack from the brain, A knowledge check before it starts, Every act cites what it relied on | SB-7901, SB-7902, SB-7903 |
| S78.2 | Knowledge at work | Stale sources slow an agent down, One front door, Ask another department's agent, What the agents learn, written down | SB-7904, SB-7905, SB-7906, SB-7907 |

## Exit gate

- [ ] No agent is hired or leaves probation without passing its knowledge check with the right cites
- [ ] Every act's receipt cites what it relied on, and an act with none never runs within a grant (LAW-43 green)
- [ ] A stale, superseded or retired source drops what relies on it to drafts; agents never publish to the brain
- [ ] Every law test still green; no new store, service or Go module

## Tickets

| Ticket | Wave / slice | Title | Laws |
|---|---|---|---|
| [SB-7901](SB-7901-induction-pack.md) | W78 / S78.1 | An induction pack from the brain | LAW-14, LAW-26, LAW-37 |
| [SB-7902](SB-7902-knowledge-check.md) | W78 / S78.1 | A knowledge check before it starts | LAW-14, LAW-37 |
| [SB-7903](SB-7903-acts-cite.md) | W78 / S78.1 | Every act cites what it relied on | LAW-14, LAW-26, LAW-39, LAW-43 (proposed) |
| [SB-7904](SB-7904-stale-slows.md) | W78 / S78.2 | Stale sources slow an agent down | LAW-26, LAW-39 |
| [SB-7905](SB-7905-front-door.md) | W78 / S78.2 | One front door | LAW-31, LAW-35, LAW-37 |
| [SB-7906](SB-7906-consult-departments.md) | W78 / S78.2 | Ask another department's agent | LAW-27, LAW-37, LAW-38 |
| [SB-7907](SB-7907-learned-notes.md) | W78 / S78.2 | What the agents learn, written down | LAW-14, LAW-28, LAW-29 |

## Decisions for the user

Waiting on the user ([30-finish-know-learn.md](../../docs/30-finish-know-learn.md#decisions-for-the-user)); the tickets assume every recommended option.
