---
title: "E87 Serve Customers Directly"
summary: "Customers get answers straight from the company's cleared knowledge at any hour and in their language, see their own requests, reach a person in one click, and the support agent replies itself only under a signed grant it loses on a slip."
---

# E87: Serve Customers Directly

> Customers get answers straight from the company's cleared knowledge at any hour and in their language, see their own requests, reach a person in one click, and the support agent replies itself only under a signed grant it loses on a slip.

**Waves:** W86 · **Tickets:** 7 · **Stories:** 2

Planned 2026-12-02 after W85, with the user. The concept is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md). Every ticket keeps to the rules there and in earlier waves: no new service the cell must run, no new store, no new third-party Go module, an agent stands in for one person and never reaches past them, customer words come only from knowledge cleared for customers, an agent speaks to a customer only under a signed grant with a person one click away, and no agent moves money.

## User stories

- **US-87.1**: As a *customer*, I want answers from the company's cleared knowledge at any hour, in my language, with my own requests in view and a person one click away, so that I'm helped without waiting. Delivered by SB-8701, SB-8702, SB-8703, SB-8704.
- **US-87.2**: As a *decider*, a *support holder* or an *operator*, I want the support agent to send replies itself only under a grant it loses on a slip, and to see how customers are served, so that customers are answered fast and safely. Delivered by SB-8705, SB-8706, SB-8707.

## Slices

| Slice | Name | Delivers | Tickets |
|---|---|---|---|
| S86.1 | Answers for customers | A help page that answers, A customer's own requests, A person one click away, Every customer language | SB-8701, SB-8702, SB-8703, SB-8704 |
| S86.2 | Replies the agent sends | Replies sent under a grant, Lose it on a slip, How customers are served | SB-8705, SB-8706, SB-8707 |

## Exit gate

- [x] The help page answers only from cleared knowledge, offers a person on every answer, and is off unless `help:` is set
- [x] A customer's signed link shows only that account's requests and commitments
- [x] A reply the agent sends passes every check under a signed grant, and a slip pauses the grant (LAW-47 green)
- [x] Every law test still green; no new store, service or Go module

## Tickets

| Ticket | Wave / slice | Title | Laws |
|---|---|---|---|
| [SB-8701](SB-8701-help-page.md) | W86 / S86.1 | A help page that answers | LAW-09, LAW-14, LAW-34, LAW-45, LAW-47 (proposed) |
| [SB-8702](SB-8702-customer-link.md) | W86 / S86.1 | A customer's own requests | LAW-07, LAW-14, LAW-35, LAW-45, LAW-47 (proposed) |
| [SB-8703](SB-8703-person-one-click.md) | W86 / S86.1 | A person one click away | LAW-14, LAW-38, LAW-45, LAW-47 (proposed) |
| [SB-8704](SB-8704-customer-languages.md) | W86 / S86.1 | Every customer language | LAW-14, LAW-28, LAW-45 |
| [SB-8705](SB-8705-replies-under-grant.md) | W86 / S86.2 | Replies sent under a grant | LAW-14, LAW-15, LAW-39, LAW-40, LAW-45, LAW-47 (proposed) |
| [SB-8706](SB-8706-lose-on-slip.md) | W86 / S86.2 | Lose it on a slip | LAW-10, LAW-39, LAW-41, LAW-47 (proposed) |
| [SB-8707](SB-8707-customers-served.md) | W86 / S86.2 | How customers are served | LAW-14, LAW-35, LAW-44, LAW-45 |

## Decisions for the user

Approved by the user on 2026-12-02 ([33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#decisions-for-the-user)), every recommended decision.
