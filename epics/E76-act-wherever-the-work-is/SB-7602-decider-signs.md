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
| Status | Done |

## Why

Only a role's holder signs a grant, even for an action a decision right gives to someone else, and grants aren't on the agent's signed record.

## Acceptance criteria

- [x] A grant for an action under a decision right isn't active until its decider has signed too
- [x] Every grant, level change, cover and act receipt joins the agent's signed record
- [x] `sb agents record` verifies the record, and a changed record fails

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Second signature on grants under a decision right
- [x] Record lines for grants, levels, cover and receipts
- [x] `sb agents record` verification
- [x] LAW-39 law test extended
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [29-jobs-reach-run.md](../../docs/29-jobs-reach-run.md#the-twenty-features).

2026-11-30: built. Decision rights `actions:` (`RightsRow.Actions`), `Grant.Decider/Kind/CosignedBy/Cosigned`, `Stewards.needsDecider`, `isWho`, `CosignGrant`, `POST /v1/me/grants/ID/cosign`, audit `grant_cosigned`; `Grant.Active` needs the co-signature. The agent's signed record gains `grants`, `hires`, `levels`, `covers` and `acts` (`recordActing`, `Cell.recordActing`), ids, dates and states only. Tested in TestActWhereverTheWorkIsThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
