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
| Status | Open |

## Why

A follow-up such as "and in Germany?" is searched as those words alone, so it finds the wrong passages.

## Acceptance criteria

- [ ] A follow-up is rewritten into one standalone search query by the gated small tier, with the space's glossary, and searched beside the original; the model still answers the person's words
- [ ] The trace keeps the query and the context view shows it; a first question is never rewritten
- [ ] A failed rewrite falls back to the original question

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Query rewrite in the ask
- [ ] Context view shows the query
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

Not started.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
