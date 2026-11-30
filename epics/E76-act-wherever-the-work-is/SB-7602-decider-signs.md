---
title: "SB-7602: Deciders sign, and the record shows it"
summary: "Only a role's holder signs a grant, even for an action a decision right gives to someone else, and grants aren't on the agent's signed record."
---

# SB-7602: Deciders sign, and the record shows it

| Field | Value |
|---|---|
| Epic | [E76 Act Wherever the Work Is](README.md) |
| Wave / slice | W75 / S75.1 |
| Stories | US-76.1 |
| Manual | [`sb-approvals(7)`](../../manual/sb-approvals.7.md), [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-audit(7)`](../../manual/sb-audit.7.md) |
| Laws | LAW-05, LAW-11, LAW-39 |
| Depends on | SB-7001, SB-7401, SB-4707 |
| Status | Open |

## Why

Only a role's holder signs a grant, even for an action a decision right gives to someone else, and grants aren't on the agent's signed record.

## Acceptance criteria

- [ ] A grant for an action under a decision right isn't active until its decider has signed too
- [ ] Every grant, level change, cover and act receipt joins the agent's signed record
- [ ] `sb agents record` verifies the record, and a changed record fails

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Second signature on grants under a decision right
- [ ] Record lines for grants, levels, cover and receipts
- [ ] `sb agents record` verification
- [ ] LAW-39 law test extended
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [29-jobs-reach-run.md](../../docs/29-jobs-reach-run.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
