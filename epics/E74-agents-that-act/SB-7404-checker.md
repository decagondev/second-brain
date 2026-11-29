---
title: "SB-7404: A second pair of eyes"
summary: "One agent's output goes out on its own say-so."
---

# SB-7404: A second pair of eyes

| Field | Value |
|---|---|
| Epic | [E74 Agents That Act](README.md) |
| Wave / slice | W73 / S73.2 |
| Stories | US-74.2 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-evals(7)`](../../manual/sb-evals.7.md) |
| Laws | LAW-09, LAW-14, LAW-40 |
| Depends on | SB-7201, SB-7202 |
| Status | Open |

## Why

One agent's output goes out on its own say-so.

## Acceptance criteria

- [ ] Code checks rules, cites, labels and recipients before anything leaves
- [ ] A small-tier checker compares the output with the step's `check:` criteria and can only add a no
- [ ] Disagreement goes to the person, and the verdict is on the receipt

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Bundled `checker` definition and suite
- [ ] Check order in code
- [ ] Verdict on receipts and value
- [ ] Tests
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned. The full description is in [28-book-orchestrate-act.md](../../docs/28-book-orchestrate-act.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
