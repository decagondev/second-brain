---
title: "SB-6307: Compare before you turn it on"
summary: "A retrieval setting would be turned on because a paper says so, not because it helps this company."
---

# SB-6307: Compare before you turn it on

| Field | Value |
|---|---|
| Epic | [E63 Sharper Answers](README.md) |
| Wave / slice | W62 / S62.2 |
| Stories | US-63.2 |
| Manual | [`sb-eval(1)`](../../manual/sb-eval.1.md), [`sb-evals(7)`](../../manual/sb-evals.7.md), [`sb-approvals(7)`](../../manual/sb-approvals.7.md) |
| Laws | LAW-16 |
| Depends on | SB-6306, SB-3101 |
| Status | Open |

## Why

A retrieval setting would be turned on because a paper says so, not because it helps this company.

## Acceptance criteria

- [ ] `sb retrieval compare --space NAME --with rerank|context|stemming|exact` runs the kept cases and found-nothing questions with and without the setting
- [ ] It prints recall at 5 and 10, the 95th percentile of time and the cost per answer, and writes nothing to the index
- [ ] `--propose` opens the manifest change with the result; a proposal that turns on a retrieval setting without a result is refused

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] `sb retrieval compare`
- [ ] Proposal check
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

Not started.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
