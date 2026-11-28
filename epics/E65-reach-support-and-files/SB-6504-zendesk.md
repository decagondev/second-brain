---
title: "SB-6504: Zendesk Help Center and tickets"
summary: "Support teams keep their answers in Zendesk, and the brain can't read it."
---

# SB-6504: Zendesk Help Center and tickets

| Field | Value |
|---|---|
| Epic | [E65 Reach Support and Files](README.md) |
| Wave / slice | W64 / S64.2 |
| Stories | US-65.2 |
| Manual | [`sb-cell(5)`](../../manual/sb-cell.5.md), [`sb-connector(3)`](../../manual/sb-connector.3.md), [`sb-ingest(7)`](../../manual/sb-ingest.7.md) |
| Laws | LAW-01, LAW-03, LAW-13 |
| Depends on | SB-6001 |
| Status | In review |

## Why

Support teams keep their answers in Zendesk, and the brain can't read it.

## Acceptance criteria

- [x] Help Center articles are read with their user segments; a segment by group or organisation resolves to those people, and a segment by tag denies
- [x] Tickets and their comments are cited only to Zendesk agents in the groups that can see them; internal notes only to agents
- [x] End users and customers are never people in the brain

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Zendesk adapter and recorded fake
- [x] Segments and groups to ACLs
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-28: built against a recorded fake (`internal/adapters/connectors/zendesk`, `tickets: zendesk`): published articles with their segments evaluated as Zendesk does (a tag segment refuses), tickets with public comments and internal notes for admins and agents in the ticket's group, never end users. Tested in TestZendesk and TestReachSupportAndSitesThroughARunningCell. In review until `sb prove SB-6504` passes on a real Zendesk.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
