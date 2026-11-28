---
title: "E63 Sharper Answers"
summary: "The right passages reach the model more often, and the brain can show it does, on the company's own documents."
---

# E63: Sharper Answers

> The right passages reach the model more often, and the brain can show it does, on the company's own documents.

**Waves:** W62 · **Tickets:** 7 · **Stories:** 2

Planned 2026-11-28 after W61, with the user. The concept is in [25-sharper-faster-wider.md](../../docs/25-sharper-faster-wider.md). Every ticket keeps to the rules there: no new service the cell must run, no new store, no new third-party Go module, at most one setting a feature, no new page, nothing widens what anyone sees, a person approves every write, the tree only narrows, agents are definitions in the release bundle, stored results are checked when read, every long run has a ceiling, one level of consultation, the AI label never comes off by itself, a rhythm only drafts and stops with its subject, a brief about a person draws only on what they published, lent access lasts one run and travels with its result, a label never drops, a model call stays in its region, a new vendor is an adapter against a recorded fake, text the brain didn't read from the source itself carries the AI mark, and a retrieval change is measured before it's on.

## User stories

- **US-63.1**: As *anyone*, I want follow-ups, ranking, chunk context, stemming and exact identifiers to find the right passages, so that answers are right more often. Delivered by SB-6301, SB-6302, SB-6303, SB-6304, SB-6305.
- **US-63.2**: As a *steward* or *admin*, I want test questions from my own documents and a comparison before any retrieval setting is on, so that a change is proven on our data. Delivered by SB-6306, SB-6307.

## Slices

| Slice | Name | Delivers | Tickets |
|---|---|---|---|
| S62.1 | Find the right passages | Follow-ups that keep their subject, A reranker, Chunks that know where they sit, Keyword search in each language, Exact names and numbers | SB-6301, SB-6302, SB-6303, SB-6304, SB-6305 |
| S62.2 | Measure it | Test questions from your own documents, Compare before you turn it on | SB-6306, SB-6307 |

## Exit gate

- [x] A follow-up finds what its subject needs, and a first question makes no extra model call
- [x] The reranker only ever sees authorised candidates, and a failing reranker leaves fused order
- [x] Kept test questions record recall per space, and a retrieval setting can't be turned on without a comparison
- [x] Every law test still green; no new store, service or Go module

## Tickets

| Ticket | Wave / slice | Title | Laws |
|---|---|---|---|
| [SB-6301](SB-6301-follow-ups.md) | W62 / S62.1 | Follow-ups that keep their subject | LAW-06, LAW-14 |
| [SB-6302](SB-6302-reranker.md) | W62 / S62.1 | A reranker | LAW-01, LAW-06, LAW-33 |
| [SB-6303](SB-6303-chunk-context.md) | W62 / S62.1 | Chunks that know where they sit | LAW-13, LAW-28 |
| [SB-6304](SB-6304-language-stemming.md) | W62 / S62.1 | Keyword search in each language | LAW-13 |
| [SB-6305](SB-6305-exact-match.md) | W62 / S62.1 | Exact names and numbers | LAW-01 |
| [SB-6306](SB-6306-test-questions.md) | W62 / S62.2 | Test questions from your own documents | LAW-06, LAW-26 |
| [SB-6307](SB-6307-compare.md) | W62 / S62.2 | Compare before you turn it on | LAW-16 |

## Decisions for the user

Approved by the user on 2026-11-28 ([25-sharper-faster-wider.md](../../docs/25-sharper-faster-wider.md#decisions-for-the-user)), every recommended decision.
