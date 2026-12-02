---
title: "SB-8503: The account at a glance"
summary: "Nobody sees a customer account whole."
---

# SB-8503: The account at a glance

| Field | Value |
|---|---|
| Epic | [E85 Keep Promises to Customers](README.md) |
| Wave / slice | W84 / S84.1 |
| Stories | US-85.1 |
| Manual | [`sb-api(3)`](../../manual/sb-api.3.md), [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-14, LAW-35, LAW-44 (proposed) |
| Depends on | SB-610, SB-6504, SB-6801, SB-4605, SB-8501 |
| Status | Open |

## Why

Nobody sees a customer account whole.

## Acceptance criteria

- [ ] `GET /v1/accounts/ID` shows open commitments, open tickets and their age, key dates, last contact and what had nothing to go on
- [ ] Each line is cited and shown as its reader can open it; there is no score

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Account view
- [ ] Web page
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [32-team-customers-drills.md](../../docs/32-team-customers-drills.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
