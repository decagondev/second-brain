---
title: "SB-8505: Cleared for customers"
summary: "A reply drafted for a customer may lean on internal knowledge."
---

# SB-8505: Cleared for customers

| Field | Value |
|---|---|
| Epic | [E85 Keep Promises to Customers](README.md) |
| Wave / slice | W84 / S84.2 |
| Stories | US-85.2 |
| Manual | [`sb-laws(7)`](../../manual/sb-laws.7.md), [`sb-citations(7)`](../../manual/sb-citations.7.md), [`sb-space(5)`](../../manual/sb-space.5.md) |
| Laws | LAW-14, LAW-32, LAW-45 (proposed) |
| Depends on | SB-5405, SB-1705, SB-6504 |
| Status | Open |

## Why

A reply drafted for a customer may lean on internal knowledge.

## Acceptance criteria

- [ ] A document is cleared with `audience: customers` on a `public` label, published by a steward, or as a Help Center article with no segment
- [ ] Every `customer`-kind draft cites only cleared documents and that customer's own threads; a failing cite's claim is dropped and held
- [ ] LAW-45 has a law test over every customer-kind draft

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] `audience:` front matter
- [ ] Cite check for customer drafts
- [ ] LAW-45 law test
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [32-team-customers-drills.md](../../docs/32-team-customers-drills.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
