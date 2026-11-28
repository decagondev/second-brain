---
title: "SB-6403: Suggestions as you type"
summary: "The ask box suggests nothing, so people retype questions and miss documents they could open at once."
---

# SB-6403: Suggestions as you type

| Field | Value |
|---|---|
| Epic | [E64 Faster to an Answer](README.md) |
| Wave / slice | W63 / S63.1 |
| Stories | US-64.1 |
| Manual | [`sb-api(3)`](../../manual/sb-api.3.md) |
| Laws | LAW-01 |
| Depends on | SB-1701, SB-2405, SB-3307, SB-6107 |
| Status | Done |

## Why

The ask box suggests nothing, so people retype questions and miss documents they could open at once.

## Acceptance criteria

- [x] After three characters the ask box suggests up to eight titles the person can open, their recent and saved questions, and the space's suggested questions
- [x] Keyboard-only and screen reader names as in SB-6107
- [x] No model call, and nothing typed is kept or traced

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Suggest endpoint
- [x] Ask box
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: built. `ask/suggest.go` (`Agent.Suggest`, `TypedSuggestion`, no embedding, no translation, no trace), `Query.Prefix` with Postgres `to_tsquery` of letters and digits only, `GET /v1/suggest`, and the web UI's `Typeahead` with recent and suggested questions. Tested in TestSuggestionsAsYouType, TestPrefixWhileTyping (Postgres) and faster.test.tsx.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
