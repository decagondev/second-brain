---
title: "SB-6505: Start on a support ticket"
summary: "A new support ticket can't start a space's agent as a Jira service request can."
---

# SB-6505: Start on a support ticket

| Field | Value |
|---|---|
| Epic | [E65 Reach Support and Files](README.md) |
| Wave / slice | W64 / S64.2 |
| Stories | US-65.2 |
| Manual | [`sb-space(5)`](../../manual/sb-space.5.md), [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-09, LAW-16 |
| Depends on | SB-6504, SB-6206, SB-5304 |
| Status | Open |

## Why

A new support ticket can't start a space's agent as a Jira service request can.

## Acceptance criteria

- [ ] A space may name one Zendesk view (sb-space(5) `support_view`) with `on: [request-received]`
- [ ] A new ticket starts the space's agent, which drafts a reply from the Help Center and solved tickets for a support agent to edit and send; nothing is sent
- [ ] The ticket is data and can't steer the draft; a view not named is never read

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] `support_view` and the event
- [ ] Draft reply
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

Not started.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
