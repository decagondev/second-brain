---
title: "E76 Act Wherever the Work Is"
summary: "Agents can act in every cell and in the systems where each job's work happens, with every act placed, signed for, reversible where it can be and proved against a recording."
---

# E76: Act Wherever the Work Is

> Agents can act in every cell and in the systems where each job's work happens, with every act placed, signed for, reversible where it can be and proved against a recording.

**Waves:** W75 · **Tickets:** 7 · **Stories:** 3

Planned 2026-11-30 after W73, with the user. The concept is in [29-jobs-reach-run.md](../../docs/29-jobs-reach-run.md). Every ticket keeps to the rules there: no new service the cell must run, no new store, no new third-party Go module, at most one setting a feature, no new page, nothing widens what anyone sees, a person approves every write one by one or through a grant they signed, the tree only narrows, agents are definitions in the release bundle, stored results are checked when read, every long run has a ceiling, the AI label never comes off by itself, a rhythm only drafts and stops with its subject, lent access lasts one run and travels with its result, a label never drops, a model call stays in its region, a new vendor is an adapter against a recorded fake, a business record is a document whose number is computed by code, an agent stands in for one person and never reaches past them, a rule is checked by code before anything leaves, delegation is three levels and visible, everything an agent did can be stopped and undone together, and a tool acts only as it was declared.

## User stories

- **US-76.1**: As an *admin*, a *decider* or an *auditor*, I want acts placed across barriers and grants signed by the decider on the agent's signed record, so that agents can act in every cell and every act can be traced to the people who allowed it. Delivered by SB-7601, SB-7602.
- **US-76.2**: As a *role holder* in sales, support or engineering, or *anyone* who writes, I want write tools for the CRM, the support desk, documents and the code host, so that agents do the work where it actually happens, reversibly. Delivered by SB-7603, SB-7604, SB-7605, SB-7606.
- **US-76.3**: As an *admin*, I want a company's own MCP tools, declared and recorded, so that agents can use our own systems without trusting what those tools say about themselves. Delivered by SB-7607.

## Slices

| Slice | Name | Delivers | Tickets |
|---|---|---|---|
| S75.1 | Every act, every cell | Acts in cells with barriers, Deciders sign, and the record shows it | SB-7601, SB-7602 |
| S75.2 | Where the work is | Act in the CRM, Act in the support desk, Write documents as drafts, Act on the code host | SB-7603, SB-7604, SB-7605, SB-7606 |
| S75.3 | Your own tools | Tools from your own MCP servers | SB-7607 |

## Exit gate

- [ ] An act across a barrier, or whose target can't be placed, is refused; LAW-22 stays green with acts
- [ ] Every new write tool runs against its recorded fake with a receipt and an undo where it has one; a tool without an undo, a reply a customer sees and a draft pull request are one tap
- [ ] An outside tool runs only as declared and recorded, and a changed tool is held (LAW-42 green)
- [ ] Every law test still green; no new store, service or Go module

## Tickets

| Ticket | Wave / slice | Title | Laws |
|---|---|---|---|
| [SB-7601](SB-7601-barrier-acts.md) | W75 / S75.1 | Acts in cells with barriers | LAW-03, LAW-22, LAW-39 |
| [SB-7602](SB-7602-decider-signs.md) | W75 / S75.1 | Deciders sign, and the record shows it | LAW-05, LAW-11, LAW-39 |
| [SB-7603](SB-7603-crm-acts.md) | W75 / S75.2 | Act in the CRM | LAW-04, LAW-05, LAW-39 |
| [SB-7604](SB-7604-support-acts.md) | W75 / S75.2 | Act in the support desk | LAW-04, LAW-05, LAW-39 |
| [SB-7605](SB-7605-doc-drafts.md) | W75 / S75.2 | Write documents as drafts | LAW-04, LAW-28, LAW-39 |
| [SB-7606](SB-7606-code-host-acts.md) | W75 / S75.2 | Act on the code host | LAW-04, LAW-05, LAW-15 |
| [SB-7607](SB-7607-own-mcp-tools.md) | W75 / S75.3 | Tools from your own MCP servers | LAW-04, LAW-09, LAW-42 (proposed) |

## Decisions for the user

Waiting on the user ([29-jobs-reach-run.md](../../docs/29-jobs-reach-run.md#decisions-for-the-user)); the tickets assume every recommended option.
