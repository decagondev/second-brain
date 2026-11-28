---
title: "SB-6306: Test questions from your own documents"
summary: "Nothing measures retrieval on a company's own documents; evals run on fixtures."
---

# SB-6306: Test questions from your own documents

| Field | Value |
|---|---|
| Epic | [E63 Sharper Answers](README.md) |
| Wave / slice | W62 / S62.2 |
| Stories | US-63.2 |
| Manual | [`sb-evals(7)`](../../manual/sb-evals.7.md), [`sb-space(5)`](../../manual/sb-space.5.md) |
| Laws | LAW-06, LAW-26 |
| Depends on | SB-4401 |
| Status | Open |

## Why

Nothing measures retrieval on a company's own documents; evals run on fixtures.

## Acceptance criteria

- [ ] Once a week the batch tier drafts up to 20 questions per space from sampled documents, each with its expected document; a steward keeps or discards each in the review list
- [ ] Each kept case runs as a person who can open its document and records recall at 5 and 10 and the expected document's rank; a retired or deleted document drops its case
- [ ] Health and the space's review show recall per space and warn when it drops by a tenth week on week

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Drafted cases and the review list
- [ ] Recall runs and health
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

Not started.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
