---
title: "SB-8202: Out of office on a real calendar"
summary: "Out of office has been tested on a copy of the stewards, never against a calendar's events."
---

# SB-8202: Out of office on a real calendar

| Field | Value |
|---|---|
| Epic | [E82 Proven, and What's Missing](README.md) |
| Wave / slice | W81 / S81.1 |
| Stories | US-82.1 |
| Manual | [`sb-cell(5)`](../../manual/sb-cell.5.md), [`sb-connector(3)`](../../manual/sb-connector.3.md) |
| Laws | LAW-12, LAW-37 |
| Depends on | SB-8004, SB-6001, SB-6002 |
| Status | In review |

## Why

Out of office has been tested on a copy of the stewards, never against a calendar's events.

## Acceptance criteria

- [ ] Recordings of a Google and an Outlook out-of-office event replay in `make check`
- [ ] The delegate answers the tap from the recorded events
- [ ] `sb prove calendar` runs against a real calendar; the real run stays In review until one is connected

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [ ] Recordings with `sb record`
- [ ] `sb prove calendar` runner
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: proposed. The full description is in [31-close-prove-team.md](../../docs/31-close-prove-team.md#the-twenty-features).

2026-11-30: built. `caltest.Event.OutOfOffice/End` (`eventType`, `end`), `graphtest.Event.ShowAs/End` with `showAs`, `end`, `isCancelled` and `responseStatus`, sam's events in `graphtest.Seeded`, the `calendar-view` step in `msgraph.Client.Script` and `testdata/recording.json`, `prove.outOfOffice` as `sb prove SB-8004`. Tested in TestAGoogleOutOfOfficeEventMakesItsOwnerAway, TestOutlookCalendar and TestFakeMatchesTheRecording. The recording's step is shaped from Graph's documented answer until `sb record graph` is run against a real tenant, and the company-learns cell test still sets away on a copy of the stewards. In review: a real calendar for `sb prove SB-8004`.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
