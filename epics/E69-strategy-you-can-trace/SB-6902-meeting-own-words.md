---
title: "SB-6902: The meeting in a team's own words"
summary: "W65 left `/issue` in chat, renaming the agenda's sections through a skill, issues from overdue waits and two of the brain's own measures out."
---

# SB-6902: The meeting in a team's own words

| Field | Value |
|---|---|
| Epic | [E69 Strategy You Can Trace](README.md) |
| Wave / slice | W68 / S68.1 |
| Stories | US-69.1 |
| Manual | [`sb-space(5)`](../../manual/sb-space.5.md), [`sb-departments(7)`](../../manual/sb-departments.7.md) |
| Laws | LAW-01, LAW-16 |
| Depends on | SB-6605, SB-6606, SB-4601 |
| Status | Done |

## Why

W65 left `/issue` in chat, renaming the agenda's sections through a skill, issues from overdue waits and two of the brain's own measures out.

## Acceptance criteria

- [x] `/issue TEXT` in Slack, Mattermost and Teams raises an issue in the channel's space
- [x] A skill renames and reorders the agenda's sections, and a skill that drops one is refused by `sb agents lint`
- [x] An overdue wait proposes one issue; `policy_read_share` and `found_nothing` are measures

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] `/issue` in the chat apps
- [x] Agenda section names from a skill
- [x] Issues from overdue waits
- [x] The two measures
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned.

2026-11-29: built. `slackapp.IssueText`, `App.RaiseIssue`, `App.SpaceOf` and `Issues`: `/issue` in Slack and Mattermost (its own command) and Teams (a message starting `/issue`); `manifest.AgendaOrder` and the `team-meeting` skill, checked when the manifest is applied (`agendaProblem`), `Stewards.AgendaSkill`, `agendaBuilder.textIn`; `Stewards.ProposeWaitIssues` from the business tick; `policy_read_share` (`Stewards.policyStatuses`) and `found_nothing` (`Stewards.Asks`) in `BrainMeasures`. Deviation: the team-meeting skill needs no `cases` and is never offered for answers. Tested in TestIssueCommandRaisesAnIssueInTheChannelsSpace, TestAgendaOrderRenamesAndReordersNeverDrops and TestStrategyYouCanTraceThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
