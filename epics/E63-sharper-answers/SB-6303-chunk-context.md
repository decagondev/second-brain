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
| Status | Open |

## Why

A chunk is indexed without its document's title or section, so a passage that says "it's 30 days" is never found by "refund window".

## Acceptance criteria

- [ ] Each chunk's embedded and keyword text gets a header: title, path or space, section and date; the header is never cited or shown as the document's words
- [ ] sb-cell(5) `ingest.context: model` adds a one-line description written by the batch tier and marked (LAW-28)
- [ ] Changing the setting rebuilds the index as an embedder change does

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Chunk header at indexing
- [ ] Model-written context through the batch tier
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

Not started.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
