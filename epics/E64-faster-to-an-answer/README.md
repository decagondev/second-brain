---
title: "E64 Faster to an Answer"
summary: "Nobody stares at a blank box: something useful shows at once, the answer follows as soon as it is checked, and an operator knows which step is slow."
---

# E64: Faster to an Answer

> Nobody stares at a blank box: something useful shows at once, the answer follows as soon as it is checked, and an operator knows which step is slow.

**Waves:** W63 · **Tickets:** 6 · **Stories:** 2

Planned 2026-11-28 after W61, with the user. The concept is in [25-sharper-faster-wider.md](../../docs/25-sharper-faster-wider.md). Every ticket keeps to the rules there: no new service the cell must run, no new store, no new third-party Go module, at most one setting a feature, no new page, nothing widens what anyone sees, a person approves every write, the tree only narrows, agents are definitions in the release bundle, stored results are checked when read, every long run has a ceiling, one level of consultation, the AI label never comes off by itself, a rhythm only drafts and stops with its subject, a brief about a person draws only on what they published, lent access lasts one run and travels with its result, a label never drops, a model call stays in its region, a new vendor is an adapter against a recorded fake, text the brain didn't read from the source itself carries the AI mark, and a retrieval change is measured before it's on.

## User stories

- **US-64.1**: As *anyone*, I want to see the steps and sources while an answer is written, stop it, and get suggestions as I type, so that I'm never left waiting. Delivered by SB-6401, SB-6402, SB-6403.
- **US-64.2**: As *anyone* or an *operator*, I want instant document answers, the brain on my phone and the time per step, so that quick things are quick and slow steps are found. Delivered by SB-6404, SB-6405, SB-6406.

## Slices

| Slice | Name | Delivers | Tickets |
|---|---|---|---|
| S63.1 | Show it while it works | See it working, Sources first, and Stop, Suggestions as you type | SB-6401, SB-6402, SB-6403 |
| S63.2 | Answer at once where it can | Instant document answers, On your phone, Where the time goes | SB-6404, SB-6405, SB-6406 |

## Exit gate

- [x] A streamed ask ends with the same response as without the stream, and no event before the cite check carries answer text (LAW-34 green)
- [x] Stop ends the model call and a stopped answer is never reused
- [x] Suggestions and document cards show only what the person can open; the phone app's cache holds no API response
- [x] Every law test still green; no new store, service or Go module

## Tickets

| Ticket | Wave / slice | Title | Laws |
|---|---|---|---|
| [SB-6401](SB-6401-see-it-working.md) | W63 / S63.1 | See it working | LAW-01, LAW-14, LAW-34 |
| [SB-6402](SB-6402-sources-first.md) | W63 / S63.1 | Sources first, and Stop | LAW-01, LAW-26 |
| [SB-6403](SB-6403-typeahead.md) | W63 / S63.1 | Suggestions as you type | LAW-01 |
| [SB-6404](SB-6404-instant-documents.md) | W63 / S63.2 | Instant document answers | LAW-01 |
| [SB-6405](SB-6405-on-your-phone.md) | W63 / S63.2 | On your phone | LAW-07 |
| [SB-6406](SB-6406-where-time-goes.md) | W63 / S63.2 | Where the time goes | LAW-07 |

## Decisions for the user

Approved by the user on 2026-11-28 ([25-sharper-faster-wider.md](../../docs/25-sharper-faster-wider.md#decisions-for-the-user)), every recommended decision.
