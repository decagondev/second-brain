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
| Status | Open |

## Why

W65 left `/issue` in chat, renaming the agenda's sections through a skill, issues from overdue waits and two of the brain's own measures out.

## Acceptance criteria

- [ ] `/issue TEXT` in Slack, Mattermost and Teams raises an issue in the channel's space
- [ ] A skill renames and reorders the agenda's sections, and a skill that drops one is refused by `sb agents lint`
- [ ] An overdue wait proposes one issue; `policy_read_share` and `found_nothing` are measures

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] `/issue` in the chat apps
- [ ] Agenda section names from a skill
- [ ] Issues from overdue waits
- [ ] The two measures
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
