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
| Status | Open |

## Why

Support teams keep their answers in Zendesk, and the brain can't read it.

## Acceptance criteria

- [ ] Help Center articles are read with their user segments; a segment by group or organisation resolves to those people, and a segment by tag denies
- [ ] Tickets and their comments are cited only to Zendesk agents in the groups that can see them; internal notes only to agents
- [ ] End users and customers are never people in the brain

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Zendesk adapter and recorded fake
- [ ] Segments and groups to ACLs
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

Not started.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
