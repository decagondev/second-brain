---
title: "SB-6901: Work to a role from anywhere"
summary: "W66 left `@role:` in the ask box, `to_role` on requests and `role` on waits out, and the reorg dry run doesn't list scheduled procedures."
---

# SB-6901: Work to a role from anywhere

| Field | Value |
|---|---|
| Epic | [E69 Strategy You Can Trace](README.md) |
| Wave / slice | W68 / S68.1 |
| Stories | US-69.1 |
| Manual | [`sb-ask(3)`](../../manual/sb-ask.3.md), [`sb-departments(7)`](../../manual/sb-departments.7.md) |
| Laws | LAW-01, LAW-12 |
| Depends on | SB-6702, SB-4806 |
| Status | Open |

## Why

W66 left `@role:` in the ask box, `to_role` on requests and `role` on waits out, and the reorg dry run doesn't list scheduled procedures.

## Acceptance criteria

- [ ] `@role:NAME` in the ask box sends the question to the role's holders
- [ ] A request's `to_role` and a wait's `role` resolve when needed and follow the role when its holders change
- [ ] `sb tree move|merge --plan` lists scheduled procedures and the roles that move

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] The ask box's role hint
- [ ] `to_role` and `role` resolution
- [ ] Scheduled procedures and roles in the reorg plan
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-29: planned.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
