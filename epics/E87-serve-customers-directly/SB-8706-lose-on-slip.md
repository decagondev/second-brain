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
| Status | Done |

## Why

A grant that keeps running after a mistake turns one bad reply into many.

## Acceptance criteria

- [x] A complaint answering a sent reply, an edited or retracted reply, two rejected samples in a week or the reopen limit pauses the grant and tells its decider with the evidence
- [x] Kill scope `customers` turns every customer-facing answer and reply into a person's reply within a minute
- [x] Drafts not yet sent are held

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Slip signals
- [x] Pause and tell the decider
- [x] Kill scope `customers`
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-twenty-features).

2026-12-02: built. `DecideSample` at `POST /v1/spaces/NAME/customers/samples/ID` (two rejected in a week is a slip), `ReportSlip` at `POST /v1/spaces/NAME/customers/slips` (complaint, edited, retracted, reopened, reported by the signer or a steward), `customerSlip` drops the head's level for `support-reply` (SB-7402) and tells the signer and decider; kill scope `customers` (`kill.ScopeCustomers`, `Checker.CustomersKilled`, `sb kill customers`, `POST /v1/admin/kill`). Complaints and reopened tickets are reported by a person, not yet read from the ticket. Tested in TestServeCustomersDirectlyThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
