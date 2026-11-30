---
title: "SB-7603: Act in the CRM"
summary: "The CRM is where sales jobs happen, and agents can only read it."
---

# SB-7603: Act in the CRM

| Field | Value |
|---|---|
| Epic | [E76 Act Wherever the Work Is](README.md) |
| Wave / slice | W75 / S75.2 |
| Stories | US-76.2 |
| Manual | [`sb-connector(3)`](../../manual/sb-connector.3.md), [`sb-actions(3)`](../../manual/sb-actions.3.md), [`sb-cell(5)`](../../manual/sb-cell.5.md) |
| Laws | LAW-04, LAW-05, LAW-39 |
| Depends on | SB-610, SB-7405, SB-7601 |
| Status | In review |

## Why

The CRM is where sales jobs happen, and agents can only read it.

## Acceptance criteria

- [x] `crm-note`, `crm-task` and `crm-field` on HubSpot, each with an undo, against a recorded fake
- [x] Only fields on sb-cell(5) `crm_fields` are written; amounts, stages to won or lost, owners and prices never are, by code
- [x] Notes and tasks may be granted at level 2, field updates at level 1 at most; a new ADR records the write scopes

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] HubSpot write adapter and recorded fake
- [x] sb-cell(5) `crm_fields` and the never-written list
- [x] Undo by restoring the value read before the act
- [x] ADR for HubSpot write scopes
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [29-jobs-reach-run.md](../../docs/29-jobs-reach-run.md#the-twenty-features).

2026-11-30: built against a recorded fake. `crm-note`, `crm-task`, `crm-field` in `ask.AgentTools` and `wire.VendorTools`; sb-space(5) `crm_fields` (in the space rather than sb-cell(5), so each department allows its own), `manifest.NeverCRMField` refusing amounts, stages, owners, prices, discounts, revenue and close dates in the manifest and in `toolChecks`. In review: a real HubSpot account, and the ADR for its write scopes, before the adapter replaces the fake.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
