// Package ollama probes an Ollama server (sb-models(7), Ollama; SB-9103): which models are
// pulled, each one's context length and abilities, its embedding size, and whether it runs
// on this machine or is a cloud model Ollama forwards to its own servers. Chat and
// embeddings go through Ollama's OpenAI-compatible /v1 endpoints with the openaicompat
// adapter; this package reads only Ollama's own API, read-only, on the standard library.
package ollama

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// ErrNotPulled is a model the server doesn't have.
var ErrNotPulled = errors.New("ollama: model not pulled")

// ErrDown is a server that can't be reached or answered badly.
var ErrDown = errors.New("ollama: server unavailable")

// Probe reads one Ollama server.
type Probe struct {
	// Base is the server's address, with or without the /v1 suffix the chat endpoint uses.
	Base string
	HTTP *http.Client
}

// Model is what the server says about one model.
type Model struct {
	Name string
	// Remote is a cloud model: Ollama forwards its requests to RemoteHost, so its prompts
	// leave the machine.
	Remote       bool
	RemoteHost   string
	Context      int
	Capabilities []string
	// EmbedDim is an embedding model's vector size, 0 for others.
	EmbedDim int
}

// Can says the model has the ability (completion, embedding, thinking, vision, tools).
func (m Model) Can(ability string) bool {
	for _, c := range m.Capabilities {
		if c == ability {
			return true
		}
	}
	return false
}

// Root is base without a trailing /v1: Ollama's own API is at the root.
func Root(base string) string {
	return strings.TrimSuffix(strings.TrimRight(base, "/"), "/v1")
}

func (p Probe) client() *http.Client {
	if p.HTTP != nil {
		return p.HTTP
	}
	return http.DefaultClient
}

func (p Probe) call(ctx context.Context, method, path string, body any, out any) (int, error) {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return 0, err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, Root(p.Base)+path, rd)
	if err != nil {
		return 0, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := p.client().Do(req)
	if err != nil {
		return 0, fmt.Errorf("%w: %v", ErrDown, err)
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return resp.StatusCode, fmt.Errorf("%w: %v", ErrDown, err)
	}
	if resp.StatusCode/100 != 2 {
		return resp.StatusCode, fmt.Errorf("%w: HTTP %d", ErrDown, resp.StatusCode)
	}
	if err := json.Unmarshal(data, out); err != nil {
		return resp.StatusCode, fmt.Errorf("%w: bad response: %v", ErrDown, err)
	}
	return resp.StatusCode, nil
}

// Version is the server's version.
func (p Probe) Version(ctx context.Context) (string, error) {
	var out struct {
		Version string `json:"version"`
	}
	_, err := p.call(ctx, http.MethodGet, "/api/version", nil, &out)
	return out.Version, err
}

type tag struct {
	Name         string   `json:"name"`
	RemoteHost   string   `json:"remote_host"`
	Capabilities []string `json:"capabilities"`
	Details      struct {
		ContextLength int `json:"context_length"`
	} `json:"details"`
}

// Tags are the models the server has pulled, cloud models included.
func (p Probe) Tags(ctx context.Context) ([]Model, error) {
	var out struct {
		Models []tag `json:"models"`
	}
	if _, err := p.call(ctx, http.MethodGet, "/api/tags", nil, &out); err != nil {
		return nil, err
	}
	ms := make([]Model, 0, len(out.Models))
	for _, t := range out.Models {
		ms = append(ms, Model{Name: t.Name, Remote: t.RemoteHost != "", RemoteHost: t.RemoteHost, Context: t.Details.ContextLength, Capabilities: t.Capabilities})
	}
	return ms, nil
}

// Show is one model: from its tag (where it runs) and /api/show (context, abilities and
// embedding size). A model the server doesn't have is ErrNotPulled, naming the command.
func (p Probe) Show(ctx context.Context, name string) (Model, error) {
	tags, err := p.Tags(ctx)
	if err != nil {
		return Model{}, err
	}
	var m Model
	found := false
	for _, t := range tags {
		if t.Name == name || t.Name == name+":latest" {
			m, found = t, true
			break
		}
	}
	if !found {
		return Model{}, fmt.Errorf("%w: %s isn't on the Ollama server; run: ollama pull %s", ErrNotPulled, name, name)
	}
	var show struct {
		Capabilities []string       `json:"capabilities"`
		ModelInfo    map[string]any `json:"model_info"`
		RemoteHost   string         `json:"remote_host"`
	}
	if code, err := p.call(ctx, http.MethodPost, "/api/show", map[string]string{"model": name}, &show); err != nil {
		if code == http.StatusNotFound {
			return Model{}, fmt.Errorf("%w: %s isn't on the Ollama server; run: ollama pull %s", ErrNotPulled, name, name)
		}
		return Model{}, err
	}
	if len(show.Capabilities) > 0 {
		m.Capabilities = show.Capabilities
	}
	if show.RemoteHost != "" {
		m.Remote, m.RemoteHost = true, show.RemoteHost
	}
	for k, v := range show.ModelInfo {
		n, ok := v.(float64)
		if !ok {
			continue
		}
		switch {
		case strings.HasSuffix(k, ".context_length") && m.Context == 0:
			m.Context = int(n)
		case strings.HasSuffix(k, ".embedding_length") && m.Can("embedding"):
			m.EmbedDim = int(n)
		}
	}
	return m, nil
}
