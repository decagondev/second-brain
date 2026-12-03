---
title: "E95 Set Up in an Afternoon"
summary: "A company's IT team goes from an empty manifest to a pilot asking real questions in one afternoon without the platform team, knows at every step what's done and what's next, has something to try before its data arrives, and knows with evidence when it's ready to go live."
---

# E95: Set Up in an Afternoon

> A company's IT team goes from an empty manifest to a pilot asking real questions in one afternoon without the platform team, knows at every step what's done and what's next, has something to try before its data arrives, and knows with evidence when it's ready to go live.

**Waves:** W94 · **Tickets:** 7 · **Stories:** 2

Planned 2026-12-03 after W92, with the user. The concept is in [35-learn-setup-sturdy.md](../../docs/35-learn-setup-sturdy.md). Every ticket keeps to the rules there and in earlier waves: progress is what a person did, never a click; samples and help are labelled and never cited as company knowledge (LAW-50 proposed); numbers about people are counts; nothing is sent to people without an admin's confirmation; no new service, store, Go module or onboarding script.

## User stories

- **US-95.1**: As an *admin* setting up a cell, I want a live setup checklist, a manifest template, sample data and guided connectors, so that the pilot is asking real questions the same afternoon. Delivered by SB-9501, SB-9502, SB-9503, SB-9504.
- **US-95.2**: As an *admin* or a *decider* running the rollout, I want invitations from templates, counts of who got going, and a go-live verdict, so that the rollout is measured and goes live on evidence. Delivered by SB-9505, SB-9506, SB-9507.

## Slices

| Slice | Name | Delivers | Tickets |
|---|---|---|---|
| S94.1 | Set up | The setup checklist, Start from a company template, Try it before your data arrives, Connect a source, guided | SB-9501, SB-9502, SB-9503, SB-9504 |
| S94.2 | Roll out | Invite people and announce it, See who got going, Ready to go live | SB-9505, SB-9506, SB-9507 |

## Exit gate

- [ ] Every setup step is read from evidence, never ticked by hand, and each fix names a manual anchor that exists
- [ ] Every company template passes `sb tenant check` as written
- [ ] Removing the sample space leaves no chunk, saved answer or share that refers to it
- [ ] Nothing is sent to people without an admin confirming the count; activation numbers hold no names

## Tickets

| Ticket | Wave / slice | Title | Laws |
|---|---|---|---|
| [SB-9501](SB-9501-setup-checklist.md) | W94 / S94.1 | The setup checklist | LAW-09 |
| [SB-9502](SB-9502-company-templates.md) | W94 / S94.1 | Start from a company template | LAW-07 |
| [SB-9503](SB-9503-sample-space.md) | W94 / S94.1 | Try it before your data arrives | LAW-01, LAW-14, LAW-50 (proposed) |
| [SB-9504](SB-9504-guided-connectors.md) | W94 / S94.1 | Connect a source, guided | LAW-07 |
| [SB-9505](SB-9505-invite-announce.md) | W94 / S94.2 | Invite people and announce it | LAW-09, LAW-12 |
| [SB-9506](SB-9506-who-got-going.md) | W94 / S94.2 | See who got going | LAW-09 |
| [SB-9507](SB-9507-ready-to-go-live.md) | W94 / S94.2 | Ready to go live | LAW-14, LAW-17 |

## Decisions for the user

Approved by the user on 2026-12-03 ([35-learn-setup-sturdy.md](../../docs/35-learn-setup-sturdy.md#decisions-for-the-user)), every recommended decision.
