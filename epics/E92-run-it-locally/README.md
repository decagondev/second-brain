---
title: "E92 Run It on Your Machine"
summary: "The whole system runs on one machine in one command, with a real model by default (Ollama with glm-5.2:cloud and nomic-embed-text), a company's worth of documents to ask about, a doctor for what goes wrong, a runbook that CI keeps true, and a fully offline mode."
---

# E92: Run It on Your Machine

> The whole system runs on one machine in one command, with a real model by default (Ollama with glm-5.2:cloud and nomic-embed-text), a company's worth of documents to ask about, a doctor for what goes wrong, a runbook that CI keeps true, and a fully offline mode.

**Waves:** W91 · **Tickets:** 7 · **Stories:** 2

Planned 2026-12-02 after W89, with the user. The concept is in [34-any-model-local.md](../../docs/34-any-model-local.md). Every ticket keeps to the rules there and in earlier waves: no new service the cell must run, no new store, no new Go module, no real names in the seeded company, the development IdP's picker on loopback only, and a model off the machine always labelled so.

## User stories

- **US-92.1**: As a *developer* or an *evaluator*, I want the whole system on my machine in one command, with a doctor, a company to try it on and a runbook that stays true, so that I can see it work and change it in an afternoon. Delivered by SB-9201, SB-9202, SB-9203, SB-9204.
- **US-92.2**: As a *developer*, an *evaluator* or an *operator*, I want a fully offline mode, a web dev loop and the same stack in containers, so that I can run it my way without anything leaving the machine when I say so. Delivered by SB-9205, SB-9206, SB-9207.

## Slices

| Slice | Name | Delivers | Tickets |
|---|---|---|---|
| S91.1 | One command | One command on your machine, A doctor for the local stack, A company to try it on, The local runbook, run by CI | SB-9201, SB-9202, SB-9203, SB-9204 |
| S91.2 | Your way | Fully offline, Change the web, see it, The same stack in containers | SB-9205, SB-9206, SB-9207 |

## Exit gate

- [ ] `make local` reaches ready on WSL with Windows Ollama and answers a seeded question with a cite; a second run changes nothing
- [ ] Every doctor failure names a fix that exists in docs/runbooks/local.md, and CI runs every `run` block of the runbook
- [ ] Offline mode makes no connection beyond loopback and the Ollama host
- [ ] Every law test still green; no new store, service or Go module

## Tickets

| Ticket | Wave / slice | Title | Laws |
|---|---|---|---|
| [SB-9201](SB-9201-make-local.md) | W91 / S91.1 | One command on your machine | LAW-07, LAW-09, LAW-49 (proposed) |
| [SB-9202](SB-9202-local-doctor.md) | W91 / S91.1 | A doctor for the local stack | LAW-07 |
| [SB-9203](SB-9203-local-seed.md) | W91 / S91.1 | A company to try it on | LAW-01, LAW-02, LAW-14 |
| [SB-9204](SB-9204-local-runbook.md) | W91 / S91.1 | The local runbook, run by CI | none new |
| [SB-9205](SB-9205-offline.md) | W91 / S91.2 | Fully offline | LAW-33, LAW-49 (proposed) |
| [SB-9206](SB-9206-web-dev-loop.md) | W91 / S91.2 | Change the web, see it | LAW-09 |
| [SB-9207](SB-9207-selfhost-ollama.md) | W91 / S91.2 | The same stack in containers | LAW-07, LAW-33 |

## Decisions for the user

Approved by the user on 2026-12-02 ([34-any-model-local.md](../../docs/34-any-model-local.md#decisions-for-the-user)), every recommended decision.
