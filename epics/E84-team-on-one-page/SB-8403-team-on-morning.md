---
title: "SB-8403: The team on the operator's morning"
summary: "The stand-up and where work waits aren't on the operator's morning."
---

# SB-8403: The team on the operator's morning

| Field | Value |
|---|---|
| Epic | [E84 The Team on One Page](README.md) |
| Wave / slice | W83 / S83.1 |
| Stories | US-84.1 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-api(3)`](../../manual/sb-api.3.md) |
| Laws | LAW-35, LAW-44 (proposed) |
| Depends on | SB-7305, SB-8301, SB-8302, SB-8303, SB-8205 |
| Status | Done |

## Why

The stand-up and where work waits aren't on the operator's morning.

## Acceptance criteria

- [x] The morning's Team part shows stand-up counts, promises near and missed, the three longest waits and roles missing knowledge
- [x] A department the operator can't count is counts only; nothing names a person

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Team part of `MorningBrief`
- [x] Web morning
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [32-team-customers-drills.md](../../docs/32-team-customers-drills.md#the-twenty-features).

2026-12-02: built. `Brief.Team` (`ask/team.go`: `BriefTeam`, `TeamStandup`, `TeamPromise`, `TeamMissing`), the flow's three longest waits and steps for operators; web `TeamPart` in `MorningBrief`. Tested in TestTheTeamOnOnePageThroughARunningCell and web `onepage.test.tsx`.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
