---
title: "SB-6303: Chunks that know where they sit"
summary: "A chunk is indexed without its document's title or section, so a passage that says 'it's 30 days' is never found by 'refund window'."
---

# SB-6303: Chunks that know where they sit

| Field | Value |
|---|---|
| Epic | [E63 Sharper Answers](README.md) |
| Wave / slice | W62 / S62.1 |
| Stories | US-63.1 |
| Manual | [`sb-cell(5)`](../../manual/sb-cell.5.md), [`sb-ingest(7)`](../../manual/sb-ingest.7.md) |
| Laws | LAW-13, LAW-28 |
| Depends on | SB-3002, SB-5604, SB-1710 |
| Status | Done |

## Why

A chunk is indexed without its document's title or section, so a passage that says "it's 30 days" is never found by "refund window".

## Acceptance criteria

- [x] Each chunk's embedded and keyword text gets a header: title, path or space, section and date; the header is never cited or shown as the document's words
- [x] sb-cell(5) `ingest.context: model` adds a one-line description written by the batch tier and marked (LAW-28)
- [x] Changing the setting rebuilds the index as an embedder change does

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Chunk header at indexing
- [x] Model-written context through the batch tier
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: built. `ingest.ContextHeader` and `Chunk.Context` (title, location, sections in the chunk, date), embedded and keyword-indexed, never cited; sb-cell(5) `ingest.context: model` adds the prompt `about`'s line; `state/index/format` rebuilds the index when it changes. Deviation: the model writes one line per document version on the small tier at ingest, not one per chunk on the batch tier, which keeps the cost to one call a version. Tested in TestChunksKnowWhereTheySit and TestHeadersAndStemming (Postgres).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
