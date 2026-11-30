---
title: "E82 Proven, and What's Missing"
summary: "What was proved with stand-ins is proved for real, and the staff says what knowledge it's missing, before a holder leaves and role by role."
---

# E82: Proven, and What's Missing

> What was proved with stand-ins is proved for real, and the staff says what knowledge it's missing, before a holder leaves and role by role.

**Waves:** W81 · **Tickets:** 7 · **Stories:** 2

Planned 2026-11-30 after W79, with the user. The concept is in [31-close-prove-team.md](../../docs/31-close-prove-team.md). Every ticket keeps to the rules there and in earlier waves: no new service the cell must run, no new store, no new third-party Go module, an agent stands in for one person and never reaches past them, a person approves every write one by one or through a grant they signed, every act shows what it relied on, and the staff's numbers count roles and agents, never a person.

## User stories

- **US-82.1**: As an *owner* or an *operator*, I want hiring, cover and the write tools proved against real systems and the docs site current, so that I can trust what's built. Delivered by SB-8201, SB-8202, SB-8203, SB-8204.
- **US-82.2**: As a *steward*, a *role holder* or a *leaving holder*, I want to know what the staff had nothing to go on, capture what I know before I leave, and see how ready each role is, so that the brain holds what the staff needs. Delivered by SB-8205, SB-8206, SB-8207.

## Slices

| Slice | Name | Delivers | Tickets |
|---|---|---|---|
| S81.1 | Proven for real | Hire to start with hired agents, Out of office on a real calendar, Write tools proven on real vendors, The docs site kept current | SB-8201, SB-8202, SB-8203, SB-8204 |
| S81.2 | What's missing | What the staff had nothing to go on, Capture it before they leave, How ready each role is | SB-8205, SB-8206, SB-8207 |

## Exit gate

- [ ] Hire to start runs with three hired job agents; out of office and every write tool replay from recordings, with `sb prove` runners
- [ ] The docs site shows every built wave, and a stale site fails `make docs`
- [ ] Gaps reach the role's holder, a leaver's answers become notes only after they confirm them, and no count ranks a person (LAW-44 green)
- [ ] Every law test still green; no new store, service or Go module

## Tickets

| Ticket | Wave / slice | Title | Laws |
|---|---|---|---|
| [SB-8201](SB-8201-hire-to-start-hired.md) | W81 / S81.1 | Hire to start with hired agents | LAW-31, LAW-37, LAW-38, LAW-39 |
| [SB-8202](SB-8202-calendar-proof.md) | W81 / S81.1 | Out of office on a real calendar | LAW-12, LAW-37 |
| [SB-8203](SB-8203-vendor-proofs.md) | W81 / S81.1 | Write tools proven on real vendors | LAW-15, LAW-39, LAW-42 |
| [SB-8204](SB-8204-site-current.md) | W81 / S81.1 | The docs site kept current | none |
| [SB-8205](SB-8205-nothing-to-go-on.md) | W81 / S81.2 | What the staff had nothing to go on | LAW-14, LAW-35, LAW-44 (proposed) |
| [SB-8206](SB-8206-capture-before-leave.md) | W81 / S81.2 | Capture it before they leave | LAW-12, LAW-14, LAW-29, LAW-30 |
| [SB-8207](SB-8207-role-readiness.md) | W81 / S81.2 | How ready each role is | LAW-14, LAW-35, LAW-44 (proposed) |

## Decisions for the user

Approved by the user on 2026-11-30 ([31-close-prove-team.md](../../docs/31-close-prove-team.md#decisions-for-the-user)), every recommended decision.
