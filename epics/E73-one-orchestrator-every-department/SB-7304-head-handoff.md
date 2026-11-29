---
title: "SB-7304: Heads hand work across"
summary: "Work that needs two departments either stalls in one or bounces between them."
---

# SB-7304: Heads hand work across

| Field | Value |
|---|---|
| Epic | [E73 One Orchestrator, Every Department](README.md) |
| Wave / slice | W72 / S72.1 |
| Stories | US-73.1 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-spaces(7)`](../../manual/sb-spaces.7.md) |
| Laws | LAW-31, LAW-38 |
| Depends on | SB-4502, SB-7204 |
| Status | Open |

## Why

Work that needs two departments either stalls in one or bounces between them.

## Acceptance criteria

- [ ] A head may hand an item to another head once, as a linked item carrying only what the receiving person can open
- [ ] A second handoff or a loop goes to the holders of both roles
- [ ] The chain shows on the board and the control room

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Work item `parent` and `from: handoff`
- [ ] Loop and depth check in code
- [ ] Chain view
- [ ] Tests
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned. The full description is in [28-book-orchestrate-act.md](../../docs/28-book-orchestrate-act.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
