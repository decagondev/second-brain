---
title: "SB-9506: See who got going"
summary: "Nobody running a rollout can tell who got going and who stalled."
---

# SB-9506: See who got going

| Field | Value |
|---|---|
| Epic | [E95 Set Up in an Afternoon](README.md) |
| Wave / slice | W94 / S94.2 |
| Stories | US-95.2 |
| Manual | [`sb-observability(7)`](../../manual/sb-observability.7.md), [`sb-admin(3)`](../../manual/sb-admin.3.md) |
| Laws | LAW-09 |
| Depends on | SB-3804, SB-3101, SB-9401 |
| Status | Done |

## Why

Nobody running a rollout can tell who got going and who stalled.

## Acceptance criteria

- [x] Per space with at least five members: signed in, asked, opened a cite, saved, came back in week two, over 30 days
- [x] The guide's completion rate, and what new members found nothing on, for stewards
- [x] Counts only: no response holds a person's id; smaller spaces grouped as other

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] The funnel report
- [ ] The console card and the report line
- [x] Tests over the fixture's traces
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-03: proposed. The full description is in [35-learn-setup-sturdy.md](../../docs/35-learn-setup-sturdy.md#the-twenty-features).

2026-12-03: server built, narrowed: `internal/core/activation` and `GET /v1/admin/activation`, `GET /v1/spaces/NAME/activation` (stewards); signed in from sessions, opened a cite and the guide from the person's onboarding state; what new members found nothing on is a count (`new_found_nothing`), since naming their questions would identify them. The console card and the weekly report line wait for the restyle.

2026-12-06: console card and the steward's row built (`Activation`, `SpaceActivation`, with the guide's completion and what new members found nothing on). No report line was added: the counts are on the console card. `setup.test.tsx`. No law changes.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
