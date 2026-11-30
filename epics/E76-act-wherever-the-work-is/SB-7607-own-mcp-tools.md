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
| Status | Done |

## Why

A company's own systems can't be reached by any agent, and an outside tool can't be trusted on its own say-so.

## Acceptance criteria

- [x] sb-cell(5) `mcp_tools` declares a server and each tool's schema, class, undo and grantability
- [x] A standard-library MCP client calls a declared tool through the tool bus as the person, payloads checked against the schema; a changed listing holds the tool
- [x] Each tool needs a recording (`sb record mcp`) before it acts, and only `internal-write` with an undo may act at level 2

## Subtasks

- [x] Update the man pages listed above first (manual first, P2)
- [x] sb-cell(5) `mcp_tools`
- [x] Standard-library MCP client adapter
- [x] Schema validation and listing check on the bus
- [x] `sb record mcp`
- [x] LAW-42 law test `laws/law42.go`
- [x] Tests
- [x] Write or extend the law tests
- [x] Devlog entry, ledger and changelog updated

## Progress

2026-11-30: planned. The full description is in [29-jobs-reach-run.md](../../docs/29-jobs-reach-run.md#the-twenty-features).

2026-11-30: built. `internal/core/argcheck` (Parse, Check, Same), `internal/adapters/agenttools/mcpclient` (JSON-RPC over HTTP and server-sent events, the listing check, `ErrHeld`) and `mcptest`; `ask.DeclaredTool`, `DeclareTools`, `ToolOf`, `ActPayload.Arguments`; sb-cell(5) `mcp_tools` (`wire.MCPServer`, `checkMCPTools`, `checkRecording`, `declareMCPTools`); `sb record mcp` (`wire.MCPRecording`, names and schemas only). LAW-42 `laws/law42.go`. Tested in TestLAW42_AToolActsOnlyAsItWasDeclared, TestSelfToolsPastTheirDeclarationAreCaught, the argcheck and mcpclient tests, and TestActWhereverTheWorkIsThroughARunningCell.

## Definition of done

See [docs/05-living-documents.md](../../docs/05-living-documents.md#definition-of-done).
