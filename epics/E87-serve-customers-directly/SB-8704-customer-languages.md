---
title: "SB-8704: Every customer language"
summary: "Customers ask in their own language; cleared knowledge is often written in one."
---

# SB-8704: Every customer language

| Field | Value |
|---|---|
| Epic | [E87 Serve Customers Directly](README.md) |
| Wave / slice | W86 / S86.1 |
| Stories | US-87.1 |
| Manual | [`sb-cell(5)`](../../manual/sb-cell.5.md), [`sb-space(5)`](../../manual/sb-space.5.md) |
| Laws | LAW-14, LAW-28, LAW-45 |
| Depends on | SB-8701, SB-6103, SB-6105 |
| Status | Open |

## Why

Customers ask in their own language; cleared knowledge is often written in one.

## Acceptance criteria

- [ ] A question in any of the cell's languages finds cleared knowledge in every language
- [ ] The answer is in the customer's language and machine-translated passages are marked
- [ ] A cleared note with `translation_of:` is cited before a machine translation

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Cross-language retrieval on the help path
- [ ] Marked translation in the answer
- [ ] `translation_of:` front matter
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
