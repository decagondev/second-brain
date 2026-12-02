package wire

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"time"

	"example.com/second-brain/internal/adapters/agenttools/mcpclient"
	"example.com/second-brain/internal/core/argcheck"
	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/record"
)

// Tools from your own MCP servers (sb-cell(5), mcp_tools; sb-agents(7); SB-7607, LAW-42): a
// company's MCP servers and, for each, the tools its agents may use, each declared with its
// schema, class and undo, and proved by a recording of the server's own listing. A tool the
// recording doesn't list with exactly the declared schema keeps the cell from starting.

// MCPServer is one of mcp_tools.
type MCPServer struct {
	Name string `json:"name"`
	URL  string `json:"url"`
	// Token sends the bearer token at vault://tenants/TENANT/mcp-NAME.
	Token bool `json:"token,omitempty"`
	// Recording is the file `sb record mcp` wrote from the server's listing.
	Recording string        `json:"recording"`
	Tools     []MCPToolDecl `json:"tools"`
}

// MCPToolDecl is one declared tool.
type MCPToolDecl struct {
	Name       string          `json:"name"`
	Class      string          `json:"class"`
	Undo       string          `json:"undo,omitempty"`
	NeverGrant bool            `json:"never_grant,omitempty"`
	Schema     json.RawMessage `json:"schema"`
	// Effects say what the tool does; money (or a name that pays, refunds or transfers) is
	// refused (LAW-48, SB-8807).
	Effects []string `json:"effects,omitempty"`
}

var (
	mcpServerRe = regexp.MustCompile(`^[a-z][a-z0-9-]{0,30}$`)
	mcpToolRe   = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_.-]{0,63}$`)
)

// MaxMCPTools is the most tools one cell declares.
const MaxMCPTools = 50

// checkMCPTools is mcp_tools: names, an https address (http only on this machine), a
// recording, and each tool's class and a schema argcheck can check all of.
func (c Config) checkMCPTools() error {
	n := 0
	seen := map[string]bool{}
	for _, s := range c.MCPTools {
		if !mcpServerRe.MatchString(s.Name) || seen[s.Name] {
			return fmt.Errorf("%w: mcp_tools: %q isn't a new short lower-case name", ErrConfig, s.Name)
		}
		seen[s.Name] = true
		u, err := url.Parse(s.URL)
		local := u != nil && (u.Hostname() == "127.0.0.1" || u.Hostname() == "localhost")
		secure := u != nil && (u.Scheme == "https" || u.Scheme == "http" && local)
		if err != nil || u.Host == "" || !secure {
			return fmt.Errorf("%w: mcp_tools.%s.url must be https", ErrConfig, s.Name)
		}
		if s.Recording == "" {
			return fmt.Errorf("%w: mcp_tools.%s needs the recording sb record mcp writes", ErrConfig, s.Name)
		}
		for _, t := range s.Tools {
			n++
			switch {
			case !mcpToolRe.MatchString(t.Name) || t.Undo != "" && !mcpToolRe.MatchString(t.Undo):
				return fmt.Errorf("%w: mcp_tools.%s: %q isn't a tool's name", ErrConfig, s.Name, t.Name)
			case t.Class != ask.ClassRead && t.Class != ask.ClassInternal && t.Class != ask.ClassExternal:
				return fmt.Errorf("%w: mcp_tools.%s.%s: class is read, internal-write or external-write", ErrConfig, s.Name, t.Name)
			case ask.MovesMoney("mcp:"+s.Name+"/"+t.Name, t.Effects):
				return fmt.Errorf("%w: mcp_tools.%s.%s moves money: an agent never moves money (LAW-48)", ErrConfig, s.Name, t.Name)
			}
			if err := argcheck.Parse(t.Schema); err != nil {
				return fmt.Errorf("%w: mcp_tools.%s.%s: %v", ErrConfig, s.Name, t.Name, err)
			}
		}
	}
	if n > MaxMCPTools {
		return fmt.Errorf("%w: mcp_tools declares %d tools; at most %d", ErrConfig, n, MaxMCPTools)
	}
	return nil
}

// MCPRecording is what `sb record mcp` writes: the server's listing, names and schemas only.
func MCPRecording(server string, ex []mcpclient.Exchange, ls []mcpclient.Listed, now time.Time) record.Recording {
	out := record.Recording{Vendor: "mcp:" + server, API: mcpclient.ProtocolVersion, Recorded: now.UTC().Format("2006-01-02")}
	body, _ := json.Marshal(map[string]any{"tools": ls})
	status := http.StatusOK
	if len(ex) > 0 {
		status = ex[len(ex)-1].Status
	}
	out.Exchanges = []record.Exchange{{Step: "tools/list", Status: status, Body: body}}
	return out
}

// checkRecording proves a server's declared tools against its recording: every declared
// tool, and every undo, listed with exactly the declared schema.
func checkRecording(s MCPServer) error {
	b, err := os.ReadFile(s.Recording)
	if err != nil {
		return fmt.Errorf("%w: mcp_tools.%s: can't read its recording", ErrConfig, s.Name)
	}
	var rec record.Recording
	if err := json.Unmarshal(b, &rec); err != nil || rec.Vendor != "mcp:"+s.Name {
		return fmt.Errorf("%w: mcp_tools.%s: the recording isn't this server's", ErrConfig, s.Name)
	}
	listed := map[string]json.RawMessage{}
	for _, x := range rec.Exchanges {
		var l struct {
			Tools []mcpclient.Listed `json:"tools"`
		}
		if json.Unmarshal(x.Body, &l) == nil {
			for _, t := range l.Tools {
				listed[t.Name] = t.Schema
			}
		}
	}
	for _, t := range s.Tools {
		got, ok := listed[t.Name]
		if !ok || !argcheck.Same(got, t.Schema) {
			return fmt.Errorf("%w: mcp_tools.%s.%s: the recording doesn't list it with the declared schema", ErrConfig, s.Name, t.Name)
		}
		if _, ok := listed[t.Undo]; t.Undo != "" && !ok {
			return fmt.Errorf("%w: mcp_tools.%s.%s: the recording doesn't list its undo %s", ErrConfig, s.Name, t.Name, t.Undo)
		}
	}
	return nil
}

// MCPClient is a server's client as the cell calls it.
func (c *Cell) mcpClient(s MCPServer) *mcpclient.Client {
	cl := &mcpclient.Client{URL: s.URL, HTTP: &http.Client{Timeout: 30 * time.Second}}
	if s.Token && c.Secret != nil {
		get := c.Secret("mcp-" + s.Name)
		cl.Token = func(ctx context.Context) (string, error) { return get(ctx) }
	}
	return cl
}

// declareMCPTools proves every declared tool against its recording, declares them to the act
// path and gives their adapters.
func (c *Cell) declareMCPTools() (map[string]ports.ActTool, error) {
	var ds []ask.DeclaredTool
	out := map[string]ports.ActTool{}
	for _, s := range c.Config.MCPTools {
		if err := checkRecording(s); err != nil {
			return nil, err
		}
		cl := c.mcpClient(s)
		for _, t := range s.Tools {
			name := "mcp:" + s.Name + "/" + t.Name
			ds = append(ds, ask.DeclaredTool{Name: name, Class: t.Class, Undo: t.Undo, NeverGrant: t.NeverGrant, Schema: t.Schema, Effects: t.Effects})
			out[name] = &mcpclient.Tool{Client: cl, Name: t.Name, UndoBy: t.Undo, Schema: t.Schema}
		}
	}
	ask.DeclareTools(ds)
	return out, nil
}
