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
| Status | Done |

## Why

Writing the first manifest means reading three man pages before anything runs.

## Acceptance criteria

- [x] `sb tenant init --template small|services|regulated` writes a commented manifest
- [x] Each template's output passes `sb tenant check` as written; `sb tenant templates` lists them
- [x] Templates are data held to the manual and the catalogue by a test; no secret or real name

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] The templates
- [x] The init and templates commands
- [x] Smoke and catalogue tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-03: proposed. The full description is in [35-learn-setup-sturdy.md](../../docs/35-learn-setup-sturdy.md#the-twenty-features).

2026-12-03: built. `internal/core/manifest/tenants/{small,services,regulated}.yaml` (embedded, commented), `manifest.TenantTemplates`, `sb tenant init FILE --template NAME` (never overwrites) and `sb tenant templates`; `TestCompanyTemplatesPassCheckAsWritten` holds each to `Check`, the catalogue, the placeholder company and no secret, and `TestTenantInitWritesATemplateThatChecks` runs init then check on each.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
