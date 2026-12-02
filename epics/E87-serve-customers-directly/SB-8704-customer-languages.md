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
| Status | Done |

## Why

Customers ask in their own language; cleared knowledge is often written in one.

## Acceptance criteria

- [x] A question in any of the cell's languages finds cleared knowledge in every language
- [x] The answer is in the customer's language and machine-translated passages are marked
- [x] A cleared note with `translation_of:` is cited before a machine translation

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Cross-language retrieval on the help path
- [x] Marked translation in the answer
- [x] `translation_of:` front matter
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-twenty-features).

2026-12-02: built. The help question's translations (`Agent.translations`, the cell's `languages`) rank passages too; the answer is in the request's `language`; `HelpCite.Translated` marks a passage in another language; a cleared note with `translation_of:` in the customer's language stands in for the one it translates (`rankHelp`). Tested by LAW-47's split and TestServeCustomersDirectlyThroughARunningCell (one language).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
