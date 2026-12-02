---
title: "SB-9004: What W83 to W85 narrowed, finished"
summary: "Each of W83 to W85 left a feature narrower than planned."
---

# SB-9004: What W83 to W85 narrowed, finished

| Field | Value |
|---|---|
| Epic | [E90 Make It Solid](README.md) |
| Wave / slice | W89 / S89.2 |
| Stories | US-90.1 |
| Manual | [`sb-space(5)`](../../manual/sb-space.5.md), [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-connector(3)`](../../manual/sb-connector.3.md) |
| Laws | LAW-14, LAW-35, LAW-44, LAW-46 |
| Depends on | SB-8605, SB-8504, SB-8501, SB-8601, SB-8403 |
| Status | Done |

## Why

Each of W83 to W85 left a feature narrower than planned.

## Acceptance criteria

- [x] Demand ahead adds key dates and project ends and joins the staffing list and quarterly planning
- [x] Tickets carry their opened date from every ticket vendor and the renewal warning on doubled tickets returns
- [x] A commitment for a role with a working agent becomes a work item; drill scenarios can live in sb-space(5) `drills:` files; a web test holds the stand-up and waits on the operator's morning

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Demand ahead inputs
- [x] Ticket opened dates
- [x] Commitments as work items
- [x] Drill files
- [x] Morning page test
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-hardening-wave).

2026-12-02: built. Demand ahead's known dates (`KnownDate`, `knownDates`: open projects ending and accounts renewing) lift their week and are named in `known`; the staffing list marks `over_capacity` with `over_known`, which quarterly planning reads (SB-8104); Linear, Zendesk and Jira tickets carry `Opened: YYYY-MM-DD`, the account view counts tickets opened in the last 90 days and the 90 before, and the renewal warning on doubled tickets is back; a confirmed commitment whose role has a working agent is a work item from `commitment`, done when it is kept; drills can be `type: drill` documents in the space (`ParseDrill`, `documents` on the drill list); web `morning.test.tsx` holds the stand-up and where work waits on the operator's morning. GitLab and GitHub issues don't carry Opened yet. Tested in `narrowed_test.go`, the atlassian tests and the web suite.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
