---
title: "SB-8706: Lose it on a slip"
summary: "A grant that keeps running after a mistake turns one bad reply into many."
---

# SB-8706: Lose it on a slip

| Field | Value |
|---|---|
| Epic | [E87 Serve Customers Directly](README.md) |
| Wave / slice | W86 / S86.2 |
| Stories | US-87.2 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-kill-switches(7)`](../../manual/sb-kill-switches.7.md) |
| Laws | LAW-10, LAW-39, LAW-41, LAW-47 (proposed) |
| Depends on | SB-8705, SB-7402, SB-7704 |
| Status | Open |

## Why

A grant that keeps running after a mistake turns one bad reply into many.

## Acceptance criteria

- [ ] A complaint answering a sent reply, an edited or retracted reply, two rejected samples in a week or the reopen limit pauses the grant and tells its decider with the evidence
- [ ] Kill scope `customers` turns every customer-facing answer and reply into a person's reply within a minute
- [ ] Drafts not yet sent are held

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Slip signals
- [ ] Pause and tell the decider
- [ ] Kill scope `customers`
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
