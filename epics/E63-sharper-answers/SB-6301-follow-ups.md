---
title: "SB-6301: Follow-ups that keep their subject"
summary: "A follow-up such as 'and in Germany?' is searched as those words alone, so it finds the wrong passages."
---

# SB-6301: Follow-ups that keep their subject

| Field | Value |
|---|---|
| Epic | [E63 Sharper Answers](README.md) |
| Wave / slice | W62 / S62.1 |
| Stories | US-63.1 |
| Manual | [`sb-ask(3)`](../../manual/sb-ask.3.md), [`sb-evals(7)`](../../manual/sb-evals.7.md) |
| Laws | LAW-06, LAW-14 |
| Depends on | SB-2901, SB-2203, SB-2706, SB-5501 |
| Status | Done |

## Why

A follow-up such as "and in Germany?" is searched as those words alone, so it finds the wrong passages.

## Acceptance criteria

- [x] A follow-up is rewritten into one standalone search query by the gated small tier, with the space's glossary, and searched beside the original; the model still answers the person's words
- [x] The trace keeps the query and the context view shows it; a first question is never rewritten
- [x] A failed rewrite falls back to the original question

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Query rewrite in the ask
- [x] Context view shows the query
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: built. `ask/rewrite.go` rewrites a later question with the bundled prompt `rewrite` on the small tier (the main one while held) from the last 8 earlier questions and the space's glossary; the query joins `Query.Also` and the embedded text, `Trace.Rewritten` keeps it and the context view shows `rewritten` to the asker. A first question, a failed or instruction-like rewrite, or one that says nothing new is never used. Tested in TestFollowUpsKeepTheirSubject.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
