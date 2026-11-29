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
| Status | Done |

## Why

One agent's output goes out on its own say-so.

## Acceptance criteria

- [x] Code checks rules, cites, labels and recipients before anything leaves
- [x] A small-tier checker compares the output with the step's `check:` criteria and can only add a no
- [x] Disagreement goes to the person, and the verdict is on the receipt

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Bundled `checker` definition and suite
- [x] Check order in code
- [x] Verdict on receipts and value
- [x] Tests
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned. The full description is in [28-book-orchestrate-act.md](../../docs/28-book-orchestrate-act.md#the-twenty-features).

2026-11-29: built. `Stewards.codeChecks` (the rules, every claim cited, the label and LAW-32, the recipients), the bundled `checker` (prompt, definition, suite `agent-checker`, the offline model's `checkerVerdict`), `CheckOutput` on the small tier, a checker's fail sending the act to its person whatever its grant, the verdict on the act. Tested in TestAgentsThatActThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
