---
title: "SB-7901: An induction pack from the brain"
summary: "An agent starts work without anyone seeing which of the company's documents it will work from."
---

# SB-7901: An induction pack from the brain

| Field | Value |
|---|---|
| Epic | [E79 Agents That Know the Company](README.md) |
| Wave / slice | W78 / S78.1 |
| Stories | US-79.1 |
| Manual | [`sb-agents(7)`](../../manual/sb-agents.7.md), [`sb-approvals(7)`](../../manual/sb-approvals.7.md) |
| Laws | LAW-14, LAW-26, LAW-37 |
| Depends on | SB-7504, SB-7502, SB-7201, SB-7206 |
| Status | Open |

## Why

An agent starts work without anyone seeing which of the company's documents it will work from.

## Acceptance criteria

- [ ] Opening a hire builds the role's pack: responsibilities, procedures, rules, precedents, decisions, terms and people, each cited
- [ ] Stale, superseded or unopenable cites are marked; a pack with stale or missing procedures can't be confirmed
- [ ] The holder confirms the pack on the proposal; the agent's prompt gets its list of cites

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] `ask.Induction` and `GET /v1/spaces/NAME/roles/ROLE/induction`
- [ ] Confirmation on the hiring proposal
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [30-finish-know-learn.md](../../docs/30-finish-know-learn.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
