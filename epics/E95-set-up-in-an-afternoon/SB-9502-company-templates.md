---
title: "SB-9502: Start from a company template"
summary: "Writing the first manifest means reading three man pages before anything runs."
---

# SB-9502: Start from a company template

| Field | Value |
|---|---|
| Epic | [E95 Set Up in an Afternoon](README.md) |
| Wave / slice | W94 / S94.1 |
| Stories | US-95.1 |
| Manual | [`sb-tenant(1)`](../../manual/sb-tenant.1.md), [`sb-tenant(5)`](../../manual/sb-tenant.5.md), [`sb-departments(7)`](../../manual/sb-departments.7.md) |
| Laws | LAW-07 |
| Depends on | SB-101, SB-1101 |
| Status | Open |

## Why

Writing the first manifest means reading three man pages before anything runs.

## Acceptance criteria

- [ ] `sb tenant init --template small|services|regulated` writes a commented manifest
- [ ] Each template's output passes `sb tenant check` as written; `sb tenant templates` lists them
- [ ] Templates are data held to the manual and the catalogue by a test; no secret or real name

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] The templates
- [ ] The init and templates commands
- [ ] Smoke and catalogue tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-03: proposed. The full description is in [35-learn-setup-sturdy.md](../../docs/35-learn-setup-sturdy.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
