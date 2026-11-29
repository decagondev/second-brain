---
title: "SB-7401: Grants"
summary: "Every agent only drafts, so a person still reads, edits and sends every piece of work by hand."
---

# SB-7401: Grants

| Field | Value |
|---|---|
| Epic | [E74 Agents That Act](README.md) |
| Wave / slice | W73 / S73.1 |
| Stories | US-74.1 |
| Manual | [`sb-approvals(7)`](../../manual/sb-approvals.7.md), [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-laws(7)`](../../manual/sb-laws.7.md) |
| Laws | LAW-04, LAW-05, LAW-15, LAW-39 (proposed) |
| Depends on | SB-7001, SB-7203, SB-4401 |
| Status | Done |

## Why

Every agent only drafts, so a person still reads, edits and sends every piece of work by hand.

## Acceptance criteria

- [x] A signed grant lets one head take one action within limits for at most 90 days, each act audited with the grant's id
- [x] Anything outside a grant takes the one-payload approval; money, people decisions, legal commitments and confidential posts are never grantable
- [x] Withdrawing a grant stops its acts within 10 seconds

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] `cell_docs` kind `grant`, signed in the web app
- [x] Tool bus path for granted acts
- [x] Never-grantable checks in code
- [x] LAW-39 law test `laws/law39.go`; `make proofs` (approvals model)
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned. The full description is in [28-book-orchestrate-act.md](../../docs/28-book-orchestrate-act.md#the-twenty-features).

2026-11-29: built. `ask.Grant`, `GrantLimits`, `Grantable` and `Grant.Covers` (never money, legal commitments, a decision about a named person, a confidential post to a channel or `mail-send`), `Stewards.SignGrant` with its terms' SHA-256 audited (`grant_signed`), `WithdrawGrant`, `GrantsOf`, `ProposeAct` and `runAct` checking the grant again when its hold ends, the audit row before the act naming `grant:ID`, `POST /v1/me/agents/SPACE/ROLE/grants`, `DELETE /v1/me/grants/ID`, `GET /v1/spaces/NAME/grants`; `cell_docs` kinds `grant` and `act`; LAW-39 `laws/law39.go`. Tested in TestLAW39_ActingIsGrantedNeverAssumed, TestSelfActingWithoutAGrantIsCaught and TestAgentsThatActThroughARunningCell. Not yet: a grant is signed by the role's holder (a decider of a decision-rights row doesn't sign yet), and it isn't on the head's signed record yet.

2026-11-29: acts run on the tool bus. Every act goes through `toolbus.Bus.RunOwn` with the bus's third approval kind, approved by its own person (`toolbus.OwnApproval`, `ByTap` or `ByGrant`): kill check, `call_tool` authorise as the person, audit row `Executing` naming `tap:USER` or `grant:gr_…` and the payload hash, approval check (the payload re-hashed, then the tap, or the grant through `Stewards.GrantHolds` as `Bus.Grants`, signed by the act's person, active and covering it that day), kill re-check, act, receipt. The separate act path is gone. Tested in TestAGrantApprovesOnlyWhatItCovers, TestOnlyItsOwnPersonsApprovalOfThisPayloadActs and TestAgentsThatActThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
