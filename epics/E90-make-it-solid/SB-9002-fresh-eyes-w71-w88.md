---
title: "SB-9002: Fresh eyes on W71 to W88"
summary: "Acts, grants, write tools and new public surfaces haven't had a review since W13."
---

# SB-9002: Fresh eyes on W71 to W88

| Field | Value |
|---|---|
| Epic | [E90 Make It Solid](README.md) |
| Wave / slice | W89 / S89.1 |
| Stories | US-90.1 |
| Manual | [`sb-laws(7)`](../../manual/sb-laws.7.md), [`sb-agents(7)`](../../manual/sb-agents.7.md) |
| Laws | LAW-03, LAW-07, LAW-09, LAW-45, LAW-47 (proposed), LAW-48 (proposed) |
| Depends on | SB-1401 |
| Status | Open |

## Why

Acts, grants, write tools and new public surfaces haven't had a review since W13.

## Acceptance criteria

- [ ] A review of W71 to W88 with findings in `security/findings.yaml`; critical and high fixed in the wave
- [ ] The threat model covers the help page, customer links, sent replies, the ledger and HR changes
- [ ] Fuzz targets for drill bodies, commitment dates, `audience` and `translation_of`, customer links and the help request

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] Review
- [ ] Threat model
- [ ] Fuzz targets
- [ ] PT-0004 checked again
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-12-02: proposed. The full description is in [33-customers-money-workforce.md](../../docs/33-customers-money-workforce.md#the-hardening-wave).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
