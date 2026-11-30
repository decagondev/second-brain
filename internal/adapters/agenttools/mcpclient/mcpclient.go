// Package mcpclient calls tools of a company's own MCP server for agents' acts (sb-agents(7),
// Tools from your own MCP servers; SB-7607, LAW-42), with the standard library only: JSON-RPC
// 2.0 over HTTP, answered as JSON or as server-sent events. Before every call it lists the
// server's tools and holds the tool when its schema there is no longer the one declared; it
// checks the arguments against the declared schema; and it keeps nothing of a result but a
// receipt. A tool's description and annotations are never read.
package mcpclient

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"

	"example.com/second-brain/internal/core/argcheck"
	"example.com/second-brain/internal/core/ports"
)

// ProtocolVersion is the MCP version the client speaks.
const ProtocolVersion = "2025-06-18"

// ErrHeld is a declared tool whose listing changed: it isn't called until it is declared
// again.
var ErrHeld = errors.New("mcpclient: the server's listing of this tool changed; it is held until declared again")

// Client is one MCP server.
type Client struct {
	URL string
	// Token is the bearer token, read for each request; nil sends none.
	Token func(ctx context.Context) (string, error)
	HTTP  *http.Client

	mu      sync.Mutex
	session string
	ready   bool
	id      int
}

// Listed is one tool as the server lists it: only its name and schema are read.
type Listed struct {
	Name   string          `json:"name"`
	Schema json.RawMessage `json:"inputSchema"`
}

// Exchange is one request and what the server answered, for a recording.
type Exchange struct {
	Step   string
	Status int
	Body   json.RawMessage
}

func (c *Client) client() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return http.DefaultClient
}

// rpc sends one request, or a notification, and reads its result.
func (c *Client) rpc(ctx context.Context, method string, params any, notify bool) (json.RawMessage, int, error) {
	c.mu.Lock()
	id := 0
	if !notify {
		c.id++
		id = c.id
	}
	session := c.session
	c.mu.Unlock()
	msg := map[string]any{"jsonrpc": "2.0", "method": method}
	if params != nil {
		msg["params"] = params
	}
	if !notify {
		msg["id"] = id
	}
	body, err := json.Marshal(msg)
	if err != nil {
		return nil, 0, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL, bytes.NewReader(body))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("MCP-Protocol-Version", ProtocolVersion)
	if c.Token != nil {
		tok, err := c.Token(ctx)
		if err != nil {
			return nil, 0, fmt.Errorf("mcpclient: the token: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	if session != "" {
		req.Header.Set("Mcp-Session-Id", session)
	}
	resp, err := c.client().Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("mcpclient: %s: %w", method, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if s := resp.Header.Get("Mcp-Session-Id"); s != "" {
		c.mu.Lock()
		c.session = s
		c.mu.Unlock()
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, resp.StatusCode, err
	}
	if notify {
		return nil, resp.StatusCode, nil
	}
	if resp.StatusCode/100 != 2 {
		return nil, resp.StatusCode, fmt.Errorf("mcpclient: %s: HTTP %d", method, resp.StatusCode)
	}
	if strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream") {
		raw = lastData(raw)
	}
	var out struct {
		Result json.RawMessage `json:"result"`
		Error  *struct {
			Code int `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, resp.StatusCode, fmt.Errorf("mcpclient: %s: not JSON-RPC", method)
	}
	if out.Error != nil {
		return nil, resp.StatusCode, fmt.Errorf("mcpclient: %s: error %d", method, out.Error.Code) // its message is data, never shown
	}
	return out.Result, resp.StatusCode, nil
}

// lastData is the last data line of a server-sent event stream.
func lastData(b []byte) []byte {
	var last []byte
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(make([]byte, 0, 64*1024), 4<<20)
	for sc.Scan() {
		if d, ok := bytes.CutPrefix(sc.Bytes(), []byte("data:")); ok {
			last = append([]byte(nil), bytes.TrimSpace(d)...)
		}
	}
	return last
}

// start initialises the session once.
func (c *Client) start(ctx context.Context) error {
	c.mu.Lock()
	ready := c.ready
	c.mu.Unlock()
	if ready {
		return nil
	}
	if _, _, err := c.rpc(ctx, "initialize", map[string]any{"protocolVersion": ProtocolVersion, "capabilities": map[string]any{},
		"clientInfo": map[string]any{"name": "second-brain", "version": "1"}}, false); err != nil {
		return err
	}
	if _, _, err := c.rpc(ctx, "notifications/initialized", nil, true); err != nil {
		return err
	}
	c.mu.Lock()
	c.ready = true
	c.mu.Unlock()
	return nil
}

// List is the server's tools, every page, with the exchanges for a recording.
func (c *Client) List(ctx context.Context) ([]Listed, []Exchange, error) {
	if err := c.start(ctx); err != nil {
		return nil, nil, err
	}
	var out []Listed
	var ex []Exchange
	cursor := ""
	for page := 0; page < 20; page++ {
		var params any
		if cursor != "" {
			params = map[string]any{"cursor": cursor}
		}
		res, status, err := c.rpc(ctx, "tools/list", params, false)
		if err != nil {
			return nil, ex, err
		}
		ex = append(ex, Exchange{Step: fmt.Sprintf("tools/list %d", page+1), Status: status, Body: res})
		var l struct {
			Tools      []Listed `json:"tools"`
			NextCursor string   `json:"nextCursor"`
		}
		if err := json.Unmarshal(res, &l); err != nil {
			return nil, ex, fmt.Errorf("mcpclient: tools/list: %w", err)
		}
		out = append(out, l.Tools...)
		if cursor = l.NextCursor; cursor == "" {
			return out, ex, nil
		}
	}
	return nil, ex, errors.New("mcpclient: tools/list: more than 20 pages")
}

// Call calls tool name with args and gives its receipt: the result's id when it has one,
// else a hash of the result. A result marked as an error is an error.
func (c *Client) Call(ctx context.Context, name string, args json.RawMessage) (string, error) {
	if err := c.start(ctx); err != nil {
		return "", err
	}
	res, _, err := c.rpc(ctx, "tools/call", map[string]any{"name": name, "arguments": args}, false)
	if err != nil {
		return "", err
	}
	var r struct {
		IsError    bool `json:"isError"`
		Structured struct {
			ID string `json:"id"`
		} `json:"structuredContent"`
	}
	if err := json.Unmarshal(res, &r); err != nil {
		return "", fmt.Errorf("mcpclient: tools/call: %w", err)
	}
	if r.IsError {
		return "", fmt.Errorf("mcpclient: %s answered an error", name)
	}
	if r.Structured.ID != "" && len(r.Structured.ID) <= 128 && !strings.ContainsAny(r.Structured.ID, " \n") {
		return name + ":" + r.Structured.ID, nil
	}
	sum := sha256.Sum256(res)
	return name + ":" + hex.EncodeToString(sum[:8]), nil
}

// Tool is one declared tool of a server as an agent's write tool.
type Tool struct {
	Client *Client
	Name   string          // the server's name for it
	UndoBy string          // the server's tool that undoes it, "" for none
	Schema json.RawMessage // as declared
}

var _ ports.ActTool = (*Tool)(nil)

// held checks the server's listing still has the tool with the declared schema.
func (t *Tool) held(ctx context.Context) error {
	ls, _, err := t.Client.List(ctx)
	if err != nil {
		return err
	}
	for _, l := range ls {
		if l.Name == t.Name && argcheck.Same(l.Schema, t.Schema) {
			return nil
		}
	}
	return ErrHeld
}

// args are an act's arguments from its payload, checked against the declared schema.
func (t *Tool) args(a ports.ToolAct) (json.RawMessage, error) {
	var p struct {
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(a.Payload, &p); err != nil || len(p.Arguments) == 0 {
		return nil, errors.New("mcpclient: the payload holds no arguments")
	}
	if err := argcheck.Check(t.Schema, p.Arguments); err != nil {
		return nil, err
	}
	return p.Arguments, nil
}

// Act implements ports.ActTool: listed as declared, the arguments checked, called once.
func (t *Tool) Act(ctx context.Context, a ports.ToolAct) (string, error) {
	args, err := t.args(a)
	if err != nil {
		return "", err
	}
	if err := t.held(ctx); err != nil {
		return "", err
	}
	return t.Client.Call(ctx, t.Name, args)
}

// Undo implements ports.ActTool: the declared undo tool, given the receipt's id.
func (t *Tool) Undo(ctx context.Context, _ ports.ToolAct, receipt string) (string, error) {
	if t.UndoBy == "" {
		return "", errors.New("mcpclient: this tool has no undo")
	}
	_, id, _ := strings.Cut(receipt, ":")
	args, err := json.Marshal(map[string]string{"receipt": id})
	if err != nil {
		return "", err
	}
	return t.Client.Call(ctx, t.UndoBy, args)
}
