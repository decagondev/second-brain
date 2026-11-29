#!/usr/bin/env python3
"""SB-405, SB-7405: no tool can be invoked except through the bus (sb-agents(7), The tool bus).

Fails on any call of a connector's Act, or of an agent write tool's Act or Undo
(`.Act(`, `.Undo(`), in non-test, non-vendor Go code outside internal/core/toolbus. The
connector contract kit (internal/core/connectorkit) and the law harness (laws/) exercise Act
on purpose and are exempt, like tests. The agents' act path (internal/core/ask) and the write
tools' adapters have no exemption. A self-test runs first, so the rule can't silently stop
matching (see BUG-0005).
"""
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
EXEMPT = ("vendor/", "internal/core/toolbus/", "internal/core/connectorkit/", "laws/")
CALL = re.compile(r"\.(Act|Undo)\(")
DEFINES = re.compile(r"\bfunc\s*\([^)]*\)\s*(Act|Undo)\(")
# The agents' act path and its tools: covered, never exempt (SB-7401, SB-7403, SB-7405).
ACT_PATHS = ("internal/core/ask/acts.go", "internal/core/ask/agenttools.go", "internal/adapters/agenttools/recorded/recorded.go")


def exempt(rel):
    return rel.startswith(EXEMPT) or rel.endswith("_test.go") or "/node_modules/" in rel


def problems_in(rel, text):
    out = []
    for n, line in enumerate(text.splitlines(), 1):
        code = line.split("//", 1)[0]
        if CALL.search(code) and not DEFINES.search(code):
            out.append(f"{rel}:{n}: calls a tool outside the tool bus (SB-405, SB-7405)")
    return out


def self_test():
    bad = "x := conn.Act(ctx, a, key)\n"
    good = "func (c *Conn) Act(ctx context.Context, a ports.Action, k ports.IdempotencyKey) (ports.Receipt, error) {\n// c.Act( in a comment\n"
    assert len(problems_in("x.go", bad)) == 1, "toolbus.py self-test: rule does not match"
    assert problems_in("x.go", good) == [], "toolbus.py self-test: rule matches good code"
    # An agent's act, or its undo, called outside the bus fails (SB-7405).
    act = "\treceipt, err := tool.Act(ctx, ports.ToolAct{Tool: a.Tool, Key: a.ID})\n"
    undo = "\trc, err := tool.Undo(ctx, ports.ToolAct{Tool: a.Tool}, a.Receipt)\n"
    for rel in ACT_PATHS:
        assert not exempt(rel), f"toolbus.py self-test: the act path {rel} is exempt"
    assert len(problems_in(ACT_PATHS[0], act + undo)) == 2, "toolbus.py self-test: an agent's act outside the bus passes"
    defs = "func (t noteReply) Act(ctx context.Context, a ports.ToolAct) (string, error) {\nfunc (t *Tool) Undo(_ context.Context, _ ports.ToolAct, receipt string) (string, error) {\n"
    assert problems_in(ACT_PATHS[1], defs) == [], "toolbus.py self-test: a write tool's own methods fail"


def main():
    self_test()
    problems = []
    for f in sorted(ROOT.rglob("*.go")):
        rel = f.relative_to(ROOT).as_posix()
        if exempt(rel):
            continue
        problems += problems_in(rel, f.read_text(encoding="utf-8"))
    for p in problems:
        print("toolbus:", p)
    print(f"toolbus: {len(problems)} problems")
    return 1 if problems else 0


if __name__ == "__main__":
    sys.exit(main())
