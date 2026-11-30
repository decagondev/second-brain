---
title: "SB-7606: Act on the code host"
summary: "A fix draft or a triage note has to be copied into the code host by hand."
---

# SB-7606: Act on the code host

| Field | Value |
|---|---|
| Epic | [E76 Act Wherever the Work Is](README.md) |
| Wave / slice | W75 / S75.2 |
| Stories | US-76.2 |
| Manual | [`sb-connector(3)`](../../manual/sb-connector.3.md), [`sb-actions(3)`](../../manual/sb-actions.3.md), [`sb-approvals(7)`](../../manual/sb-approvals.7.md) |
| Laws | LAW-04, LAW-05, LAW-15 |
| Depends on | SB-1103, SB-6503, SB-4206, SB-7405 |
| Status | Open |

## Why

A fix draft or a triage note has to be copied into the code host by hand.

## Acceptance criteria

- [ ] `issue-comment`, `issue-label` and `draft-pr` on GitHub and GitLab, against recorded fakes
- [ ] `draft-pr` opens a draft on a new `agent/ITEM` branch and never pushes to an existing branch, merges, marks ready or changes settings
- [ ] Each is undone (comment deleted, label removed, draft closed and branch deleted), and `draft-pr` is level 1 at most

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] GitHub and GitLab write adapters and fakes
- [ ] Branch naming and the refused operations
- [ ] Undo for each tool
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [29-jobs-reach-run.md](../../docs/29-jobs-reach-run.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
