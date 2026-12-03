---
title: "SB-9406: Ask Second Brain about itself"
summary: "Questions about using the product go to a person, when the product's own manual could answer them with cites."
---

# SB-9406: Ask Second Brain about itself

| Field | Value |
|---|---|
| Epic | [E94 Learn It in Minutes](README.md) |
| Wave / slice | W93 / S93.2 |
| Stories | US-94.2 |
| Manual | [`sb-ask(3)`](../../manual/sb-ask.3.md), [`sb-spaces(7)`](../../manual/sb-spaces.7.md), [`sb-laws(7)`](../../manual/sb-laws.7.md) |
| Laws | LAW-01, LAW-14, LAW-50 (proposed) |
| Depends on | SB-9405, SB-3002, SB-5602 |
| Status | Done |

## Why

Questions about using the product go to a person, when the product's own manual could answer them with cites.

## Acceptance criteria

- [x] A built-in `help` space from the manual (and, for admins, the runbooks), rebuilt with each release, holding no tenant data
- [x] Asked from the help panel or by choosing the space; answers cite manual sections through the normal path
- [x] Never cited in a company answer and never answering in a company space (LAW-50 proposed)

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] The help space and its indexing at release
- [x] The law test (LAW-50 proposed)
- [ ] Eval cases for the help space
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-12-03: proposed. The full description is in [35-learn-setup-sturdy.md](../../docs/35-learn-setup-sturdy.md#the-twenty-features).

2026-12-03: built, narrowed. `internal/core/helpdocs` chunks the release's embedded manual into its own index (members get the member pages, operators every page; runbooks stay out, since they name hosts and commands an admin reads in the repository), cited `help:PAGE@1`; asked only through `POST /v1/manual/ask`, whose agent sees no other index and no tenant data. `ask.Apart` keeps `help` and `sample` out of usage, adoption, reports and agent value. LAW-50 proposed (`TestLAW50_SamplesAndHelpStayApart`, `TestSelfApartSpacesAreCaught`); `TestHelpSpaceThroughARunningCell` asks it as a member and an admin. Eval cases are the cell test's, since the help index is built per release.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
