---
title: "SB-7701: Standing orders"
summary: "Every recurring piece of work needs someone to type the instruction and press Run again."
---

# SB-7701: Standing orders

| Field | Value |
|---|---|
| Epic | [E77 The Company Runs on Its Staff](README.md) |
| Wave / slice | W76 / S76.1 |
| Stories | US-77.1 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-space(5)`](../../manual/sb-space.5.md), [`sb-approvals(7)`](../../manual/sb-approvals.7.md) |
| Laws | LAW-29, LAW-38, LAW-39 |
| Depends on | SB-7301, SB-4801, SB-7401 |
| Status | Open |

## Why

Every recurring piece of work needs someone to type the instruction and press Run again.

## Acceptance criteria

- [ ] An operator or a role holder may sign a plan with a schedule as a standing order for at most 90 days
- [ ] Each scheduled run starts without Run, only with the same items and ceiling, and acts only within grants
- [ ] A run that would differ doesn't start and asks its signer; withdrawing stops the next run

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] `cell_docs` kind `standing-order`, signed in the web app
- [ ] Scheduled runs in the notify job
- [ ] Difference check and question to the signer
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [29-jobs-reach-run.md](../../docs/29-jobs-reach-run.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
