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
| Status | Done |

## Why

The heads' notice and the staffing list name an endpoint, and a delegate can only be set through the API.

## Acceptance criteria

- [x] Propose the hire on the heads' notice, each staffing line and an empty seat on the org chart opens a prefilled proposal
- [x] A holder names or clears a delegate from people who may open the space, and sees taps answered for them
- [x] No new endpoint; the accessibility suite passes

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Propose the hire buttons in the web app
- [x] Delegate setting on the role's page
- [x] Web tests and accessibility
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: proposed. The full description is in [31-close-prove-team.md](../../docs/31-close-prove-team.md#the-twenty-features).

2026-11-30: built. `RoleAgent.Hirable` for stewards on an agent with no decided hiring, `MyAgent.Delegate` (`delegateOf`); web `StaffingCard` and Propose the hire on the chart (`proposeHire`), the delegate form and **Waiting on you as a delegate** with Do it in `MyAgents`. The delegate is an email the cell checks (SB-8004 refuses anyone who can't open the space), not a list of the space's members, which no endpoint gives a holder. Tested in TestCloseTheLoopsThroughARunningCell and web `close.test.tsx`.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
