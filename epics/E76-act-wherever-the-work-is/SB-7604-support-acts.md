---
title: "SB-7604: Act in the support desk"
summary: "Support agents can triage tickets in their head but not tag, route or note them in the desk."
---

# SB-7604: Act in the support desk

| Field | Value |
|---|---|
| Epic | [E76 Act Wherever the Work Is](README.md) |
| Wave / slice | W75 / S75.2 |
| Stories | US-76.2 |
| Manual | [`sb-connector(3)`](../../manual/sb-connector.3.md), [`sb-actions(3)`](../../manual/sb-actions.3.md), [`sb-laws(7)`](../../manual/sb-laws.7.md) |
| Laws | LAW-04, LAW-05, LAW-39 |
| Depends on | SB-6504, SB-6206, SB-7405 |
| Status | Open |

## Why

Support agents can triage tickets in their head but not tag, route or note them in the desk.

## Acceptance criteria

- [ ] `support-tag`, `support-priority`, `support-assign` and `support-note` on Zendesk and Jira Service Management, against recorded fakes
- [ ] Tags, priority and group are undone by restoring them; `support-note` has no undo and is level 1
- [ ] `support-reply`, which a customer sees, is level 1 always and can't be granted

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Zendesk and Jira Service Management write adapters and fakes
- [ ] Undo for tags, priority and group
- [ ] Level caps for tools without an undo and for customer replies
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [29-jobs-reach-run.md](../../docs/29-jobs-reach-run.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
