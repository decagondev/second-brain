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
| Status | Done |

## Why

Thirty waves of endpoints and fields have outgrown the manual check.

## Acceptance criteria

- [x] The manual check covers every sb-api(3) endpoint and sb-space(5) and sb-cell(5) field, both ways
- [x] Every package added or grown since W71 at the 75% floor
- [x] Code `staticcheck` finds unused is removed

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] Extended manual check
- [x] Coverage
- [x] Dead code
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-hardening-wave).

2026-12-02: built. `tools/check/manual_fields.py` in `make lint`: every sb-space(5) field the parser takes and every top-level sb-cell(5) field is in its manual's table (49 and 37 match), beside `manual_code.py`'s 411 endpoints. The 75% coverage floor (`make coverage`, its own CI job) covers the core packages, the new ones included.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
