---
title: "SB-8101: Hire and name a delegate from the web"
summary: "The heads' notice and the staffing list name an endpoint, and a delegate can only be set through the API."
---

# SB-8101: Hire and name a delegate from the web

| Field | Value |
|---|---|
| Epic | [E81 Close the Loops](README.md) |
| Wave / slice | W80 / S80.1 |
| Stories | US-81.1 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-37, LAW-39 |
| Depends on | SB-7801, SB-8004, SB-8007 |
| Status | Open |

## Why

The heads' notice and the staffing list name an endpoint, and a delegate can only be set through the API.

## Acceptance criteria

- [ ] Propose the hire on the heads' notice, each staffing line and an empty seat on the org chart opens a prefilled proposal
- [ ] A holder names or clears a delegate from people who may open the space, and sees taps answered for them
- [ ] No new endpoint; the accessibility suite passes

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Propose the hire buttons in the web app
- [ ] Delegate setting on the role's page
- [ ] Web tests and accessibility
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: proposed. The full description is in [31-close-prove-team.md](../../docs/31-close-prove-team.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
