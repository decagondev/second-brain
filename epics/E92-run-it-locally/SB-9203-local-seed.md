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
| Status | Open |

## Why

A fresh local cell has nothing in it, so the first question has nothing to answer from.

## Acceptance criteria

- [ ] `make local-seed` loads `examples/local/`: a department tree, about forty synthetic documents, people, hired agents and starter questions
- [ ] Ten seeded questions pass the citation suite on the extractive model; the support steward can't see finance's documents
- [ ] Seeding twice changes nothing; no real names

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] `examples/local/`
- [ ] The seed command
- [ ] Seed eval cases
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [34-any-model-local.md](../../docs/34-any-model-local.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
