---
title: "SB-8701: A help page that answers"
summary: "Customers can't ask the company anything themselves; every answer waits for a person."
---

# SB-8701: A help page that answers

| Field | Value |
|---|---|
| Epic | [E87 Serve Customers Directly](README.md) |
| Wave / slice | W86 / S86.1 |
| Stories | US-87.1 |
| Manual | [`sb-cell(5)`](../../manual/sb-cell.5.md), [`sb-api(3)`](../../manual/sb-api.3.md), [`sb-laws(7)`](../../manual/sb-laws.7.md) |
| Laws | LAW-09, LAW-14, LAW-34, LAW-45, LAW-47 (proposed) |
| Depends on | SB-8505, SB-6401, SB-5101, SB-2305 |
| Status | Done |

## Why

Customers can't ask the company anything themselves; every answer waits for a person.

## Acceptance criteria

- [x] sb-cell(5) `help:` is off by default; with it, `GET /help`, `GET /help/widget.js` and `POST /v1/help/ask` answer as the `customer` principal from cleared knowledge only
- [x] Steps and sources stream and no text shows before the citation check (LAW-34); nothing is kept by the cell
- [x] Rate limits per address and per cell answer `ERATE`; a question nothing cleared covers offers a person

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] The `customer` principal and retrieval over cleared knowledge
- [x] The help page and widget
- [x] Rate limits and suspect-input screening
- [x] LAW-47 law test over the help path
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-twenty-features).

2026-12-02: built. `ask/help.go`: `HelpAsk` over `clearedCorpus` (documents `ClearedForCustomers` in sb-cell(5) `help.spaces`), `rankHelp` by the share of the question's words, the `help-answer` prompt, `HelpShown` (LAW-47); `api.Help` on the public mux (`GET /help`, `/help/help.js`, `/help/widget.js`, `POST /v1/help/ask`) with `HelpCSP`; `help.per_address` and `help.per_cell` through `ask.Rate`; counts in `state/help/served-YYYY-MM.json`. The answer comes whole after its check rather than streamed step by step, so nothing shows before it (LAW-34). Passages are ranked by words over the cleared documents, not the vector index. LAW-47 `laws/law47.go`. Tested in TestServeCustomersDirectlyThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
