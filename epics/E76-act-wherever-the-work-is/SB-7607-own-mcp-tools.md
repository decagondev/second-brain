---
title: "SB-7607: Tools from your own MCP servers"
summary: "A company's own systems can't be reached by any agent, and an outside tool can't be trusted on its own say-so."
---

# SB-7607: Tools from your own MCP servers

| Field | Value |
|---|---|
| Epic | [E76 Act Wherever the Work Is](README.md) |
| Wave / slice | W75 / S75.3 |
| Stories | US-76.3 |
| Manual | [`sb-cell(5)`](../../manual/sb-cell.5.md), [`sb-actions(3)`](../../manual/sb-actions.3.md), [`sb-laws(7)`](../../manual/sb-laws.7.md) |
| Laws | LAW-04, LAW-09, LAW-42 (proposed) |
| Depends on | SB-3801, SB-6002, SB-7405 |
| Status | Open |

## Why

A company's own systems can't be reached by any agent, and an outside tool can't be trusted on its own say-so.

## Acceptance criteria

- [ ] sb-cell(5) `mcp_tools` declares a server and each tool's schema, class, undo and grantability
- [ ] A standard-library MCP client calls a declared tool through the tool bus as the person, payloads checked against the schema; a changed listing holds the tool
- [ ] Each tool needs a recording (`sb record mcp`) before it acts, and only `internal-write` with an undo may act at level 2

## Subtasks

- [ ] Update the man pages listed above first (manual first, P2)
- [ ] sb-cell(5) `mcp_tools`
- [ ] Standard-library MCP client adapter
- [ ] Schema validation and listing check on the bus
- [ ] `sb record mcp`
- [ ] LAW-42 law test `laws/law42.go`
- [ ] Tests
- [ ] Write or extend the law tests
- [ ] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [29-jobs-reach-run.md](../../docs/29-jobs-reach-run.md#the-twenty-features).

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
