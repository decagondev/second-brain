---
title: "SB-6404: Instant document answers"
summary: "A question that is really 'where's the travel policy' still waits for a model."
---

# SB-6404: Instant document answers

| Field | Value |
|---|---|
| Epic | [E64 Faster to an Answer](README.md) |
| Wave / slice | W63 / S63.2 |
| Stories | US-64.2 |
| Manual | [`sb-ask(3)`](../../manual/sb-ask.3.md), [`sb-api(3)`](../../manual/sb-api.3.md) |
| Laws | LAW-01 |
| Depends on | SB-6305, SB-6401, SB-3004 |
| Status | Done |

## Why

A question that is really "where's the travel policy" still waits for a model.

## Acceptance criteria

- [x] When the question is mostly a document's title, the response first shows that document card (title, owner, last reviewed, space), and the stream sends it at once
- [x] **Ask about it** scopes the next question to the document; the answer still follows unless stopped
- [x] A title the person can't open shows nothing

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Title match
- [x] Document card
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: built. `Agent.documentCard` over the allowed chunks, `Response.Document`, the `document` step, and the web UI's `DocumentCard` with **Ask about it**. Tested in TestStepsSourcesAndStop.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
