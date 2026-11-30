---
title: "SB-7704: Stop and undo everything an agent did"
summary: "When an agent goes wrong, its acts have to be found and undone one by one."
---

# SB-7704: Stop and undo everything an agent did

| Field | Value |
|---|---|
| Epic | [E77 The Company Runs on Its Staff](README.md) |
| Wave / slice | W76 / S76.2 |
| Stories | US-77.2 |
| Manual | [`sb-kill-switches(7)`](../../manual/sb-kill-switches.7.md), [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-laws(7)`](../../manual/sb-laws.7.md) |
| Laws | LAW-05, LAW-10, LAW-41 (proposed) |
| Depends on | SB-4702, SB-7403, SB-4604 |
| Status | Open |

## Why

When an agent goes wrong, its acts have to be found and undone one by one.

## Acceptance criteria

- [ ] **Stop this agent** pauses it everywhere, stops every held act and lists its acts in a window with receipts
- [ ] **Undo all** undoes each undoable act through the tool bus with a receipt, and lists the rest with whom to tell
- [ ] Every level drops to 0 and an incident-review draft opens, all within 60 seconds

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] **Stop this agent** and **Undo all** in the web app and API
- [ ] Batch undo through the tool bus
- [ ] Incident-review draft with the act list
- [ ] LAW-41 law test `laws/law41.go`
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [29-jobs-reach-run.md](../../docs/29-jobs-reach-run.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
