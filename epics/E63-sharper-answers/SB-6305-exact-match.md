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
| Status | Done |

## Why

Ticket keys, error codes and part numbers are matched only as loosely as any other words.

## Acceptance criteria

- [x] Identifiers (ticket keys, error codes, invoice and part numbers, file names) and quoted phrases are matched exactly in their own lane
- [x] An exact match ranks above fused results from the same space, and the trace marks the lane that found each chunk
- [x] A quoted phrase returns only chunks that contain it, or says none does; an exact match the person can't open is not returned

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Identifier detection
- [x] Exact lane in the index
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: built. `ask/exact.go` finds identifiers and quoted phrases, `Query.Exact` and `Candidate.ExactRank` in both indexes (Postgres with escaped ILIKE), `retrieve.Fuse` puts the exact lane first, a quoted phrase no allowed chunk holds is named in `not_found` with no model call, and the retrieval view shows `exact_rank`. Tested in TestExactNamesAndNumbers and TestExactLane (Postgres).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
