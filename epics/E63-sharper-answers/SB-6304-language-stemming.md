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
| Status | Open |

## Why

Keyword search uses Postgres's `simple` configuration, so "invoices" doesn't find "invoice" in any language.

## Acceptance criteria

- [ ] Each chunk's keyword vector uses the text search configuration of its detected language (english, german, french, spanish, italian, dutch); anything else stays `simple`
- [ ] A question is searched in its own language and in each translation's language
- [ ] A migration rebuilds the column in place

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Language detection at indexing
- [ ] Per-language tsvector and query
- [ ] Migration
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

Not started.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
