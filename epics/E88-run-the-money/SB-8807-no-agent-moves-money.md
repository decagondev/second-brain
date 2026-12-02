---
title: "SB-8807: No agent moves money, and what each department costs"
summary: "Nothing yet says, as a law, that an agent never pays, approves a bill or changes bank details."
---

# SB-8807: No agent moves money, and what each department costs

| Field | Value |
|---|---|
| Epic | [E88 Run the Money](README.md) |
| Wave / slice | W87 / S87.2 |
| Stories | US-88.2 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-laws(7)`](../../manual/sb-laws.7.md), [`sb-space(5)`](../../manual/sb-space.5.md) |
| Laws | LAW-39, LAW-42, LAW-44, LAW-48 (proposed) |
| Depends on | SB-8801, SB-7705, SB-7401 |
| Status | Done |

## Why

Nothing yet says, as a law, that an agent never pays, approves a bill or changes bank details.

## Acceptance criteria

- [x] LAW-48: a tool declaring the effect `money` is refused by the tool bus, failed by `sb agents lint` and can't be named in a grant
- [x] A law test covers the whole catalogue and a crafted company MCP tool
- [x] Each space's home shows its ledger spend, top vendors and AI staff cost

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Tool effect `money`
- [x] LAW-48 law test
- [x] Spend on the space's home
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-twenty-features).

2026-12-02: built. `MovesMoney` and `ErrMoney`: `Grantable`, `ProposeAct`, `DeclareTools` and the tool bus's `ownTools` refuse a tool declaring effect `money` or named to pay, refund, transfer, charge, approve a bill or change bank or payee details; sb-cell(5) `mcp_tools` `effects`, refused at `checkMCPTools`; LAW-48 `laws/law48.go`. `SpendOf` at `GET /v1/spaces/NAME/spend` (sb-space(5) `ledger_class`), web `MoneyCard`. The refusal is at the cell's configuration (`sb cell check-config`) rather than `sb agents lint`. Tested in TestRunTheMoneyThroughARunningCell, TestAToolThatMovesMoneyIsNeverDeclared and web `money.test.tsx`.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
