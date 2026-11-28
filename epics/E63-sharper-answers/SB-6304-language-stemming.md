---
title: "SB-6304: Keyword search in each language"
summary: "Keyword search uses Postgres's `simple` configuration, so 'invoices' doesn't find 'invoice' in any language."
---

# SB-6304: Keyword search in each language

| Field | Value |
|---|---|
| Epic | [E63 Sharper Answers](README.md) |
| Wave / slice | W62 / S62.1 |
| Stories | US-63.1 |
| Manual | [`sb-ingest(7)`](../../manual/sb-ingest.7.md) |
| Laws | LAW-13 |
| Depends on | SB-6103 |
| Status | Done |

## Why

Keyword search uses Postgres's `simple` configuration, so "invoices" doesn't find "invoice" in any language.

## Acceptance criteria

- [x] Each chunk's keyword vector uses the text search configuration of its detected language (english, german, french, spanish, italian, dutch); anything else stays `simple`
- [x] A question is searched in its own language and in each translation's language
- [x] A migration rebuilds the column in place

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Language detection at indexing
- [x] Per-language tsvector and query
- [x] Migration
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: built. `ingest.LanguageOf` tells en, de, fr, es, it or nl from common words; the Postgres index writes `tsv` from the header and text in `simple` and the chunk's language, and searches a query in `simple` and each of the cell's languages; an index with a generated `tsv` is converted in place. The in-memory index still matches exact words. Tested in TestLanguageOf and TestHeadersAndStemming.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
