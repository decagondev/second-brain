---
title: "SB-8803: Every variance explained"
summary: "A variance is a number with no reason until someone digs."
---

# SB-8803: Every variance explained

| Field | Value |
|---|---|
| Epic | [E88 Run the Money](README.md) |
| Wave / slice | W87 / S87.1 |
| Stories | US-88.1 |
| Manual | [`sb-space(5)`](../../manual/sb-space.5.md), [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-14, LAW-35, LAW-43 |
| Depends on | SB-8801, SB-8802, SB-6905, SB-6805 |
| Status | Open |

## Why

A variance is a number with no reason until someone digs.

## Acceptance criteria

- [ ] After a close, actual against budget and last year by account and department
- [ ] Each variance over the threshold (default 10% and $1,000) gets causes found by code and worded with cites; an uncited cause is dropped
- [ ] The lines go into the monthly business review

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Comparison by code
- [ ] Cause finding
- [ ] Worded, cited lines
- [ ] Threshold in sb-space(5)
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
