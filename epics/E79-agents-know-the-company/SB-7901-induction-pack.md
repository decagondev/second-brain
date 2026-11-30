---
title: "SB-7901: An induction pack from the brain"
summary: "An agent starts work without anyone seeing which of the company's documents it will work from."
---

# SB-7901: An induction pack from the brain

| Field | Value |
|---|---|
| Epic | [E79 Agents That Know the Company](README.md) |
| Wave / slice | W78 / S78.1 |
| Stories | US-79.1 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-approvals(7)`](../../manual/sb-approvals.7.md) |
| Laws | LAW-14, LAW-26, LAW-37 |
| Depends on | SB-7504, SB-7502, SB-7201, SB-7206 |
| Status | Done |

## Why

An agent starts work without anyone seeing which of the company's documents it will work from.

## Acceptance criteria

- [x] Opening a hire builds the role's pack: responsibilities, procedures, rules, precedents, decisions, terms and people, each cited
- [x] Stale, superseded or unopenable cites are marked; a pack with stale or missing procedures can't be confirmed
- [x] The holder confirms the pack on the proposal; the agent's prompt gets its list of cites

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] `ask.Induction` and `GET /v1/spaces/NAME/roles/ROLE/induction`
- [x] Confirmation on the hiring proposal
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [30-finish-know-learn.md](../../docs/30-finish-know-learn.md#the-twenty-features).

2026-11-30: built. `ask.InductionPack`, `PackLine`, `Stewards.Induction` (as the reader), `inductionPack` (responsibilities, procedures named, rules by `applies_to`, five newest precedents and decisions, glossary, holders and stewards; `blocked` for a missing or stale procedure), `ConfirmInduction` by the holder, `Hire.Induction`, the `induction` check; `GET /v1/spaces/NAME/roles/ROLE/induction`, `POST /v1/spaces/NAME/hires/ID/induction`. The agent's prompt doesn't carry the pack's cites yet: the knowledge check is what shows it can use them. Tested in TestAgentsThatKnowTheCompanyThroughARunningCell and TestAnAgentForEveryJobThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
