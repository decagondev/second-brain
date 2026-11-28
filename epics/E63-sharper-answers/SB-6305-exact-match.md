---
title: "SB-6305: Exact names and numbers"
summary: "Ticket keys, error codes and part numbers are matched only as loosely as any other words."
---

# SB-6305: Exact names and numbers

| Field | Value |
|---|---|
| Epic | [E63 Sharper Answers](README.md) |
| Wave / slice | W62 / S62.1 |
| Stories | US-63.1 |
| Manual | [`sb-ask(3)`](../../manual/sb-ask.3.md), [`sb-ingest(7)`](../../manual/sb-ingest.7.md) |
| Laws | LAW-01 |
| Depends on | SB-5507 |
| Status | Open |

## Why

Ticket keys, error codes and part numbers are matched only as loosely as any other words.

## Acceptance criteria

- [ ] Identifiers (ticket keys, error codes, invoice and part numbers, file names) and quoted phrases are matched exactly in their own lane
- [ ] An exact match ranks above fused results from the same space, and the trace marks the lane that found each chunk
- [ ] A quoted phrase returns only chunks that contain it, or says none does; an exact match the person can't open is not returned

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Identifier detection
- [ ] Exact lane in the index
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

Not started.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
