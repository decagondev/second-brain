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
| Status | Open |

## Why

Customers can't ask the company anything themselves; every answer waits for a person.

## Acceptance criteria

- [ ] sb-cell(5) `help:` is off by default; with it, `GET /help`, `GET /help/widget.js` and `POST /v1/help/ask` answer as the `customer` principal from cleared knowledge only
- [ ] Steps and sources stream and no text shows before the citation check (LAW-34); nothing is kept by the cell
- [ ] Rate limits per address and per cell answer `ERATE`; a question nothing cleared covers offers a person

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] The `customer` principal and retrieval over cleared knowledge
- [ ] The help page and widget
- [ ] Rate limits and suspect-input screening
- [ ] LAW-47 law test over the help path
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
