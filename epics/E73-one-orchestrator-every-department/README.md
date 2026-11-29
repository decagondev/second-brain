---
title: "E73 One Orchestrator, Every Department"
summary: "An operator gives an instruction in plain words and the heads of each department plan, do and report it, with every person who must step in asked and every step visible."
---

# E73: One Orchestrator, Every Department

> An operator gives an instruction in plain words and the heads of each department plan, do and report it, with every person who must step in asked and every step visible.

**Waves:** W72 · **Tickets:** 7 · **Stories:** 2

Planned 2026-11-29 after W70, with the user. The concept is in [28-book-orchestrate-act.md](../../docs/28-book-orchestrate-act.md). Every ticket keeps to the rules there: no new service the cell must run, no new store, no new third-party Go module, at most one setting a feature, no new page, nothing widens what anyone sees, a person approves every write one by one or through a grant they signed, the tree only narrows, agents are definitions in the release bundle, stored results are checked when read, every long run has a ceiling, the AI label never comes off by itself, a rhythm only drafts and stops with its subject, lent access lasts one run and travels with its result, a label never drops, a model call stays in its region, a new vendor is an adapter against a recorded fake, a business record is a document whose number is computed by code, an agent stands in for one person and never reaches past them, a rule is checked by code before anything leaves, and delegation is two levels and visible.

## User stories

- **US-73.1**: As an *operator* or an *admin*, I want an orchestrator I can talk to anywhere, which plans across a head for every department and reports back, so that I can run the company by asking. Delivered by SB-7301, SB-7302, SB-7303, SB-7304.
- **US-73.2**: As an *operator*, an *admin* or an *owner*, I want a morning brief, a control room and a rehearsal over last month's real work, so that I can see what the agents do and trust them before I hand work over. Delivered by SB-7305, SB-7306, SB-7307.

## Slices

| Slice | Name | Delivers | Tickets |
|---|---|---|---|
| S72.1 | The orchestrator and the heads | The orchestrator, A head for every department, Talk to it anywhere, Heads hand work across | SB-7301, SB-7302, SB-7303, SB-7304 |
| S72.2 | Seeing it work | The operator's morning, The control room, Rehearse before you hand over | SB-7305, SB-7306, SB-7307 |

## Exit gate

- [x] Nothing an orchestrator plans runs before the operator presses Run, and its report shows only what the operator can open (LAW-38 green)
- [x] Each of the 12 heads passes lint and its eval suite
- [x] Every work item is on the control room with its state, cost and the person it waits on; a rehearsal sends nothing
- [x] Every law test still green; no new store, service or Go module

## Tickets

| Ticket | Wave / slice | Title | Laws |
|---|---|---|---|
| [SB-7301](SB-7301-orchestrator.md) | W72 / S72.1 | The orchestrator | LAW-09, LAW-26, LAW-38 (proposed) |
| [SB-7302](SB-7302-heads.md) | W72 / S72.1 | A head for every department | LAW-06, LAW-09, LAW-37 |
| [SB-7303](SB-7303-talk-anywhere.md) | W72 / S72.1 | Talk to it anywhere | LAW-01, LAW-14, LAW-26 |
| [SB-7304](SB-7304-head-handoff.md) | W72 / S72.1 | Heads hand work across | LAW-31, LAW-38 |
| [SB-7305](SB-7305-operator-morning.md) | W72 / S72.2 | The operator's morning | LAW-26, LAW-35 |
| [SB-7306](SB-7306-control-room.md) | W72 / S72.2 | The control room | LAW-10, LAW-35 |
| [SB-7307](SB-7307-rehearse.md) | W72 / S72.2 | Rehearse before you hand over | LAW-01, LAW-29, LAW-31 |

## Decisions for the user

Approved by the user on 2026-11-29 ([28-book-orchestrate-act.md](../../docs/28-book-orchestrate-act.md#decisions-for-the-user)), every recommended decision.
