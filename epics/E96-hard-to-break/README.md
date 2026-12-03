---
title: "E96 Hard to Break"
summary: "An upgrade is checked before it starts, a configuration mistake explains itself, every error tells a person what to do, and the cell notices a broken answer path and an unrestorable backup before anyone else does."
---

# E96: Hard to Break

> An upgrade is checked before it starts, a configuration mistake explains itself, every error tells a person what to do, and the cell notices a broken answer path and an unrestorable backup before anyone else does.

**Waves:** W95 · **Tickets:** 6 · **Stories:** 2

Planned 2026-12-03 after W92, with the user. The concept is in [35-learn-setup-sturdy.md](../../docs/35-learn-setup-sturdy.md). Every ticket keeps to the rules there and in earlier waves: progress is what a person did, never a click; samples and help are labelled and never cited as company knowledge (LAW-50 proposed); numbers about people are counts; nothing is sent to people without an admin's confirmation; no new service, store, Go module or onboarding script.

## User stories

- **US-96.1**: As an *operator*, I want upgrades checked before they start, configuration errors that explain themselves and errors people can act on, so that mistakes are caught early and fixed without a support call. Delivered by SB-9601, SB-9602, SB-9603.
- **US-96.2**: As an *operator* or a *member*, I want an hourly end-to-end probe, a status page and backups proven every week, so that the cell notices trouble before people do. Delivered by SB-9604, SB-9605, SB-9606.

## Slices

| Slice | Name | Delivers | Tickets |
|---|---|---|---|
| S95.1 | Before it breaks | Check before you upgrade, Configuration that explains itself, Errors people can act on | SB-9601, SB-9602, SB-9603 |
| S95.2 | Notice first | A question asked every hour, A status page for members, Backups proven every week | SB-9604, SB-9605, SB-9606 |

## Exit gate

- [ ] The updater refuses a release whose preflight fails, and `--force` is audited
- [ ] Every configuration key and every error code has a manual anchor and a remedy in every catalogue language (tests)
- [ ] A broken answer path alerts within two hours, and a drill that can't verify the copy's audit chain fails
- [ ] Every law test still green; no new store, service or Go module

## Tickets

| Ticket | Wave / slice | Title | Laws |
|---|---|---|---|
| [SB-9601](SB-9601-upgrade-preflight.md) | W95 / S95.1 | Check before you upgrade | LAW-17 |
| [SB-9602](SB-9602-config-explains.md) | W95 / S95.1 | Configuration that explains itself | none new |
| [SB-9603](SB-9603-actionable-errors.md) | W95 / S95.1 | Errors people can act on | LAW-07 |
| [SB-9604](SB-9604-hourly-probe.md) | W95 / S95.2 | A question asked every hour | LAW-14, LAW-50 (proposed) |
| [SB-9605](SB-9605-status-page.md) | W95 / S95.2 | A status page for members | LAW-01, LAW-09 |
| [SB-9606](SB-9606-weekly-drill.md) | W95 / S95.2 | Backups proven every week | LAW-13, LAW-17 |

## Decisions for the user

Approved by the user on 2026-12-03 ([35-learn-setup-sturdy.md](../../docs/35-learn-setup-sturdy.md#decisions-for-the-user)), every recommended decision.
