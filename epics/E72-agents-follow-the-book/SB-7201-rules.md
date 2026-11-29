---
title: "SB-7201: Rules agents can't break"
summary: "The platform's LAW-xx protect the platform, but the company's own rules are prose in policies that nothing checks before an agent's work leaves."
---

# SB-7201: Rules agents can't break

| Field | Value |
|---|---|
| Epic | [E72 Agents That Follow the Book](README.md) |
| Wave / slice | W71 / S71.1 |
| Stories | US-72.1 |
| Manual | [`sb-departments(7)`](../../manual/sb-departments.7.md), [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-laws(7)`](../../manual/sb-laws.7.md), [`sb-errors(7)`](../../manual/sb-errors.7.md) |
| Laws | LAW-03, LAW-14, LAW-40 (proposed) |
| Depends on | SB-4103, SB-6701, SB-7001 |
| Status | Done |

## Why

The platform's LAW-xx protect the platform, but the company's own rules are prose in policies that nothing checks before an agent's work leaves.

## Acceptance criteria

- [x] A document with `type: rule` names its owner, what it applies to and one check code can run
- [x] Every agent draft, report and action is checked before it is queued, shown or sent; a broken rule blocks and goes to the owner
- [x] A check that can't run blocks, and a team can't drop its department's rule

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] `ask.ParseRule` and the check language
- [x] `ask.CheckRules` on every agent output path
- [x] Audit kind `rule_blocked`; queue item for the rule's owner
- [x] LAW-40 law test `laws/law40.go` through the red ratchet
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned. The full description is in [28-book-orchestrate-act.md](../../docs/28-book-orchestrate-act.md#the-twenty-features).

2026-11-29: built. `ask.ParseRule`, `ParseCheck` and `CheckRule` (amount_at_most, never_words, recipients_within, label_at_most, field_required, never_about_person), `CheckRules`, `Blocks`, `RulesUp` and `Stewards.RulesFor` up the tree, `Stewards.Guard` on every agent draft (`AgentDraftFor`), procedure step and head draft, audit `guardrail`/`rule_blocked`, the owner's **A rule stopped …** (`RuleBlock`), `ErrRuleBlocked` as `EPERM`, `GET /v1/spaces/NAME/rules`; LAW-40 `laws/law40.go`. Tested in TestRulesBlockByCode, TestLAW40_ARuleIsCheckedByCodeBeforeAnythingLeaves, TestSelfARuleThatLetsUnknownPassIsCaught and TestAgentsFollowTheBookThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
