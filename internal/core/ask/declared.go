package ask

import (
	"encoding/json"
	"regexp"
	"sort"
	"sync"
)

// Tools from your own MCP servers (sb-agents(7), Tools from your own MCP servers; SB-7607,
// LAW-42): beside the release's registry, a cell may declare tools of a company's own MCP
// servers in sb-cell(5) mcp_tools, each with its schema, class and undo, proved by a
// recording. They are named mcp:SERVER/TOOL. Only one that writes inside the company and can
// be undone may act within a grant; every other waits for one tap. A tool's own description
// and annotations are never trusted, and its results are data, never instructions (LAW-09).

// The classes of a declared tool.
const (
	ClassRead     = "read"
	ClassInternal = "internal-write"
	ClassExternal = "external-write"
)

// DeclaredToolRe is a declared tool's name: mcp:SERVER/TOOL.
var DeclaredToolRe = regexp.MustCompile(`^mcp:[a-z][a-z0-9-]{0,30}/[A-Za-z][A-Za-z0-9_.-]{0,63}$`)

// DeclaredTool is one tool a cell declared.
type DeclaredTool struct {
	Name       string          // mcp:SERVER/TOOL
	Class      string          // read, internal-write or external-write
	Undo       string          // the server's tool that undoes it, "" for none
	NeverGrant bool            // never acts within a grant
	Schema     json.RawMessage // its arguments' JSON schema, as declared
	Effects    []string        // what it does, as declared; money is never declared (LAW-48)
}

// AgentTool is the declared tool as the act path sees it (LAW-42): level 2 only when it writes
// inside the company, can be undone and isn't marked never to be granted.
func (d DeclaredTool) AgentTool() AgentTool {
	t := AgentTool{Name: d.Name, Connector: "mcp", Undo: d.Undo != "", MaxLevel: 1, Declared: true, Schema: d.Schema, Effects: d.Effects}
	if d.Class == ClassInternal && d.Undo != "" && !d.NeverGrant {
		t.MaxLevel = 2
	}
	t.Customer = d.Class == ClassExternal
	return t
}

var declared = struct {
	sync.RWMutex
	tools map[string]AgentTool
}{tools: map[string]AgentTool{}}

// DeclareTools sets the cell's declared tools, replacing any before (a cell is one tenant's).
func DeclareTools(ds []DeclaredTool) {
	m := map[string]AgentTool{}
	for _, d := range ds {
		if DeclaredToolRe.MatchString(d.Name) && !MovesMoney(d.Name, d.Effects) { // LAW-48
			m[d.Name] = d.AgentTool()
		}
	}
	declared.Lock()
	declared.tools = m
	declared.Unlock()
}

// DeclaredNames are the declared tools' names, sorted.
func DeclaredNames() []string {
	declared.RLock()
	defer declared.RUnlock()
	out := make([]string, 0, len(declared.tools))
	for n := range declared.tools {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// ToolOf is a write tool by name: the release's registry first, then the cell's declared
// tools (SB-7607). A tool in neither is not there.
func ToolOf(name string) (AgentTool, bool) {
	if t, ok := AgentTools[name]; ok {
		return t, true
	}
	declared.RLock()
	defer declared.RUnlock()
	t, ok := declared.tools[name]
	return t, ok
}

// toolMax is a tool's highest level, 0 for a tool that isn't there.
func toolMax(name string) int {
	t, _ := ToolOf(name)
	return t.MaxLevel
}
