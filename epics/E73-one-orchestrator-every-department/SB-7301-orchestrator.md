---
title: "SB-7301: The orchestrator"
summary: "An operator can ask and research, but can't give one instruction and have it planned across departments, delegated, tracked and reported."
---

# SB-7301: The orchestrator

| Field | Value |
|---|---|
| Epic | [E73 One Orchestrator, Every Department](README.md) |
| Wave / slice | W72 / S72.1 |
| Stories | US-73.1 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-ask(3)`](../../manual/sb-ask.3.md), [`sb-tenant(5)`](../../manual/sb-tenant.5.md), [`sb-laws(7)`](../../manual/sb-laws.7.md) |
| Laws | LAW-09, LAW-26, LAW-38 (proposed) |
| Depends on | SB-4201, SB-7204, SB-7302 |
| Status | Open |

## Why

An operator can ask and research, but can't give one instruction and have it planned across departments, delegated, tracked and reported.

## Acceptance criteria

- [ ] `chief-of-staff` plans at most 10 work items for the heads from the instruction alone, and nothing runs before Run
- [ ] Each head works as its person; the report shows a result only where the operator can open every cite, and counts the rest
- [ ] A plan stops at `orchestrator_usd` or the budgets

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Bundled `chief-of-staff` definition, prompt and suite
- [ ] `/v1/orchestrator` plan, run, stop and report
- [ ] sb-tenant(5) `orchestrator_usd`
- [ ] LAW-38 law test `laws/law38.go`
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned. The full description is in [28-book-orchestrate-act.md](../../docs/28-book-orchestrate-act.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
