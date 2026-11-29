package ports

import "context"

// ToolAct is one act an agent's write tool does as a person (SB-7405): which tool, in which
// space, on what, with which payload, as whom, under one idempotency key.
type ToolAct struct {
	Tool, Space, Target string
	Payload             []byte
	User, Email         string
	Key                 string
}

// ActTool is an agent's write tool, an adapter against its vendor (or a recorded fake): Act
// acts once under the act's Key and returns a receipt, "" being none (LAW-05); Undo reverses a
// done act and returns the undo's receipt. Only the tool bus calls either
// (sb-agents(7), The tool bus; tools/check/toolbus.py).
type ActTool interface {
	Act(ctx context.Context, a ToolAct) (receipt string, err error)
	Undo(ctx context.Context, a ToolAct, receipt string) (string, error)
}
