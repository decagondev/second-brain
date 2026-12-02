---
title: "SB-9007: The manual and the code agree again"
summary: "Thirty waves of endpoints and fields have outgrown the manual check."
---

# SB-9007: The manual and the code agree again

| Field | Value |
|---|---|
| Epic | [E90 Make It Solid](README.md) |
| Wave / slice | W89 / S89.3 |
| Stories | US-90.1 |
| Manual | [`sb-api(3)`](../../manual/sb-api.3.md), [`sb-space(5)`](../../manual/sb-space.5.md), [`sb-cell(5)`](../../manual/sb-cell.5.md) |
| Laws | LAW-16 |
| Depends on | SB-1404, SB-1405 |
| Status | Open |

## Why

Thirty waves of endpoints and fields have outgrown the manual check.

## Acceptance criteria

- [ ] The manual check covers every sb-api(3) endpoint and sb-space(5) and sb-cell(5) field, both ways
- [ ] Every package added or grown since W71 at the 75% floor
- [ ] Code `staticcheck` finds unused is removed

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Extended manual check
- [ ] Coverage
- [ ] Dead code
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-hardening-wave).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
