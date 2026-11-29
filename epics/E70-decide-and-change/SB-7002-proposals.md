---
title: "SB-7002: Proposals that end in a decision"
summary: "A written proposal has no decider or deadline, so it never ends."
---

# SB-7002: Proposals that end in a decision

| Field | Value |
|---|---|
| Epic | [E70 Decide and Change](README.md) |
| Wave / slice | W69 / S69.1 |
| Stories | US-70.1 |
| Manual | [`sb-departments(7)`](../../manual/sb-departments.7.md), [`sb-api(3)`](../../manual/sb-api.3.md) |
| Laws | LAW-09, LAW-16, LAW-29 |
| Depends on | SB-7001, SB-4902, SB-3702 |
| Status | Done |

## Why

A written proposal has no decider or deadline, so it never ends.

## Acceptance criteria

- [x] A document with `type: proposal` asks its consulted for input through their queue
- [x] At `decide_by` the decider gets a summary by code and decides Agree, Decline or Rework
- [x] Agree or Decline drafts a decision note the decider publishes; a `kind` takes the decider from the chart

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] `ask.ParseProposal`
- [x] Input items and the summary
- [x] The decision draft
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned.

2026-11-29: built. `ask.ParseProposal`, `ProposalMeta` on `StewardQuestion` and `StewardItem`, `Stewards.OpenProposal` (the business tick, `Cell.decide`), `GiveInput`, `DueProposals`, `DecideProposal`, `decisionDraft` (kind `decisions`, `SavedThread.Front` with `decider`, `proposal`, `informs`), `OpenProposals`, `POST /v1/me/proposals/ID/input|decide`, `GET /v1/spaces/NAME/open-proposals`; web `MyProposalsCard`. Deviation: the decision is published by a steward, as every note is (W16), not by the decider. Tested in TestDecideAndChangeThroughARunningCell and decide.test.tsx.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
