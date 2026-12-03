---
title: "SB-9403: What can I ask?"
summary: "People don't know what the brain can answer, and a starter that names knowledge they can't open is worse than none."
---

# SB-9403: What can I ask?

| Field | Value |
|---|---|
| Epic | [E94 Learn It in Minutes](README.md) |
| Wave / slice | W93 / S93.1 |
| Stories | US-94.1 |
| Manual | [`sb-ask(3)`](../../manual/sb-ask.3.md), [`sb-departments(7)`](../../manual/sb-departments.7.md), [`sb-space(5)`](../../manual/sb-space.5.md) |
| Laws | LAW-01, LAW-14 |
| Depends on | SB-3307, SB-4906, SB-9203 |
| Status | Open |

## Why

People don't know what the brain can answer, and a starter that names knowledge they can't open is worse than none.

## Acceptance criteria

- [ ] Starters per department template in `catalogue.json`, offered in a space only after the evals job answered one there with a cite
- [ ] A person sees a starter only if they can open at least one of its cited documents now (LAW-01)
- [ ] Try it asks as the person; stewards can hide a starter

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] `starters` in the catalogue and its test
- [ ] The evals job's starter check
- [ ] The gallery
- [ ] Law and web tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-03: proposed. The full description is in [35-learn-setup-sturdy.md](../../docs/35-learn-setup-sturdy.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
