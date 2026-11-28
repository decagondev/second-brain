---
title: "E66 Run the Week"
summary: "Every team starts its week from the same few numbers, a ranked list of what's wrong, and an agenda nobody had to write."
---

# E66: Run the Week

> Every team starts its week from the same few numbers, a ranked list of what's wrong, and an agenda nobody had to write.

**Waves:** W65 · **Tickets:** 7 · **Stories:** 2

Planned 2026-11-28 after W64, with the user. The concept is in [26-week-roles-dates.md](../../docs/26-week-roles-dates.md). Every ticket keeps to the rules there: no new service the cell must run, no new store, no new third-party Go module, at most one setting a feature, no new page, nothing widens what anyone sees, a person approves every write, the tree only narrows, agents are definitions in the release bundle, stored results are checked when read, every long run has a ceiling, one level of consultation, the AI label never comes off by itself, a rhythm only drafts and stops with its subject, a brief about a person draws only on what they published, lent access lasts one run and travels with its result, a label never drops, a model call stays in its region, a new vendor is an adapter against a recorded fake, text the brain didn't read from the source itself carries the AI mark, a retrieval change is measured before it's on, and a business record is a document whose number is computed by code.

## User stories

- **US-66.1**: As *anyone* or an *owner*, I want metrics computed from where the numbers live, on a scorecard per space and behind each goal's key results, so that everyone sees the same numbers. Delivered by SB-6601, SB-6602, SB-6603, SB-6604.
- **US-66.2**: As *anyone* or a *steward*, I want an issues list and a weekly meeting that drafts its agenda and closes its own loop, so that the week's problems get worked. Delivered by SB-6605, SB-6606, SB-6607.

## Slices

| Slice | Name | Delivers | Tickets |
|---|---|---|---|
| S65.1 | Numbers | Metrics, Numbers from where they live, A scorecard per space, Key results that move themselves | SB-6601, SB-6602, SB-6603, SB-6604 |
| S65.2 | The weekly meeting | An issues list, The weekly team meeting, The meeting closes its own loop | SB-6605, SB-6606, SB-6607 |

## Exit gate

- [x] A metric's value is computed by code from its source, and a viewer who can't open the source sees it counted, never shown (LAW-35 green)
- [x] A red metric or a goal at risk proposes one issue, not one a week
- [x] The weekly agenda and what the meeting closed wait for the steward; nothing is sent
- [x] Every law test still green; no new store, service or Go module

## Tickets

| Ticket | Wave / slice | Title | Laws |
|---|---|---|---|
| [SB-6601](SB-6601-metrics.md) | W65 / S65.1 | Metrics | LAW-01, LAW-14 |
| [SB-6602](SB-6602-metric-sources.md) | W65 / S65.1 | Numbers from where they live | LAW-01, LAW-07, LAW-14 |
| [SB-6603](SB-6603-scorecard.md) | W65 / S65.1 | A scorecard per space | LAW-01, LAW-24, LAW-35 |
| [SB-6604](SB-6604-key-results.md) | W65 / S65.1 | Key results that move themselves | LAW-14, LAW-35 |
| [SB-6605](SB-6605-issues.md) | W65 / S65.2 | An issues list | LAW-01, LAW-16 |
| [SB-6606](SB-6606-team-meeting.md) | W65 / S65.2 | The weekly team meeting | LAW-14, LAW-29 |
| [SB-6607](SB-6607-meeting-loop.md) | W65 / S65.2 | The meeting closes its own loop | LAW-09, LAW-29 |

## Decisions for the user

Approved by the user on 2026-11-28 ([26-week-roles-dates.md](../../docs/26-week-roles-dates.md#decisions-for-the-user)), every recommended decision.
