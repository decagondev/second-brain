---
title: "SB-9203: A company to try it on"
summary: "A fresh local cell has nothing in it, so the first question has nothing to answer from."
---

# SB-9203: A company to try it on

| Field | Value |
|---|---|
| Epic | [E92 Run It on Your Machine](README.md) |
| Wave / slice | W91 / S91.1 |
| Stories | US-92.1 |
| Manual | [`sb-tour(7)`](../../manual/sb-tour.7.md), [`sb-idp(1)`](../../manual/sb-idp.1.md) |
| Laws | LAW-01, LAW-02, LAW-14 |
| Depends on | SB-9201, SB-3901 |
| Status | Done |

## Why

A fresh local cell has nothing in it, so the first question has nothing to answer from.

## Acceptance criteria

- [x] `make local-seed` loads `examples/local/`: a department tree, about forty synthetic documents, people, hired agents and starter questions
- [x] Ten seeded questions pass the citation suite on the extractive model; the support steward can't see finance's documents
- [x] Seeding twice changes nothing; no real names

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] `examples/local/`
- [x] The seed command
- [x] Seed eval cases
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [34-any-model-local.md](../../docs/34-any-model-local.md#the-twenty-features).

2026-12-02: built. `examples/local`: the manifest (operations with a night-shift team, support, finance), thirty-two documents with folder ACLs (help articles cleared for customers among them), six people and starter questions; `sb local seed` over SCIM, idempotent through `--ids`. Thirty-two documents rather than about forty: enough for every space and starter question. Tested in TestSeededCompanyThroughARunningCell (ten questions each cite their document as the person who'd ask; the support lead never gets finance's budget) and run for real.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
