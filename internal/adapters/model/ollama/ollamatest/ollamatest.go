// Package ollamatest is a recorded fake of an Ollama server (SB-9103), its shapes taken
// from Ollama 0.40 on 2026-12-02: /api/version, /api/tags and /api/show for a cloud model
// (glm-5.2:cloud), a local one (llama3.1:8b) and an embedder (nomic-embed-text), and the
// OpenAI-compatible /v1/chat/completions and /v1/embeddings. Chat is answered by a
// modeltest fake with no key, so tests can make it think, fail or rate-limit.
package ollamatest

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync"

	"example.com/second-brain/internal/adapters/model/modeltest"
)

// Model is one model the fake has pulled.
type Model struct {
	Name         string
	RemoteHost   string // set for a cloud model
	Context      int
	Capabilities []string
	EmbedDim     int
}

// Recorded are the models on the machine the shapes were recorded from.
var Recorded = []Model{
	{Name: "glm-5.2:cloud", RemoteHost: "https://ollama.com:443", Context: 1000000, Capabilities: []string{"completion", "tools", "thinking"}},
	{Name: "llama3.1:8b", Context: 131072, Capabilities: []string{"completion", "tools"}},
	{Name: "gemma2:9b", Context: 8192, Capabilities: []string{"completion"}},
	{Name: "nomic-embed-text:latest", Context: 2048, Capabilities: []string{"embedding"}, EmbedDim: 768},
}

// Fake is one fake Ollama server.
type Fake struct {
	*httptest.Server
	Chat *modeltest.Fake

	mu     sync.Mutex
	models []Model
	paths  []string
}

// New starts a fake with the recorded models whose chat answers reply.
func New(reply string) *Fake {
	f := &Fake{Chat: modeltest.New("", reply), models: append([]Model(nil), Recorded...)}
	chat, _ := url.Parse(f.Chat.URL)
	proxy := httputil.NewSingleHostReverseProxy(chat)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/version", func(w http.ResponseWriter, _ *http.Request) {
		f.saw("/api/version")
		writeJSON(w, map[string]string{"version": "0.40.17"})
	})
	mux.HandleFunc("GET /api/tags", func(w http.ResponseWriter, _ *http.Request) {
		f.saw("/api/tags")
		var out []map[string]any
		for _, m := range f.Models() {
			t := map[string]any{"name": m.Name, "model": m.Name, "capabilities": m.Capabilities,
				"details": map[string]any{"context_length": m.Context}}
			if m.RemoteHost != "" {
				t["remote_host"], t["remote_model"] = m.RemoteHost, strings.SplitN(m.Name, ":", 2)[0]
			}
			out = append(out, t)
		}
		writeJSON(w, map[string]any{"models": out})
	})
	mux.HandleFunc("POST /api/show", func(w http.ResponseWriter, r *http.Request) {
		f.saw("/api/show")
		var req struct{ Model string }
		_ = json.NewDecoder(r.Body).Decode(&req)
		m, ok := f.find(req.Model)
		if !ok {
			http.Error(w, `{"error":"model '`+req.Model+`' not found"}`, http.StatusNotFound)
			return
		}
		family := strings.SplitN(strings.SplitN(m.Name, ":", 2)[0], ".", 2)[0]
		writeJSON(w, map[string]any{"capabilities": m.Capabilities,
			"model_info": map[string]any{family + ".context_length": m.Context, family + ".embedding_length": m.EmbedDim}})
	})
	mux.HandleFunc("POST /v1/embeddings", func(w http.ResponseWriter, r *http.Request) {
		f.saw("/v1/embeddings")
		body, _ := io.ReadAll(r.Body)
		var req struct {
			Model string `json:"model"`
			Input any    `json:"input"`
		}
		_ = json.Unmarshal(body, &req)
		m, ok := f.find(req.Model)
		if !ok || m.EmbedDim == 0 {
			http.Error(w, `{"error":"not an embedding model"}`, http.StatusBadRequest)
			return
		}
		var inputs []string
		switch v := req.Input.(type) {
		case string:
			inputs = []string{v}
		case []any:
			for _, x := range v {
				s, _ := x.(string)
				inputs = append(inputs, s)
			}
		}
		var data []map[string]any
		for i, s := range inputs {
			vec := make([]float64, m.EmbedDim)
			for j, c := range s {
				vec[(j+int(c))%m.EmbedDim] += 1
			}
			data = append(data, map[string]any{"object": "embedding", "index": i, "embedding": vec})
		}
		writeJSON(w, map[string]any{"object": "list", "data": data, "model": req.Model})
	})
	mux.HandleFunc("/v1/", func(w http.ResponseWriter, r *http.Request) {
		f.saw(r.URL.Path)
		proxy.ServeHTTP(w, r)
	})
	f.Server = httptest.NewServer(mux)
	return f
}

// Close stops both servers.
func (f *Fake) Close() { f.Server.Close(); f.Chat.Close() }

// Models are the models the fake has pulled.
func (f *Fake) Models() []Model {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]Model(nil), f.models...)
}

// Remove makes the fake forget a model, as if it was never pulled.
func (f *Fake) Remove(name string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i, m := range f.models {
		if m.Name == name {
			f.models = append(f.models[:i], f.models[i+1:]...)
			return
		}
	}
}

// Paths are the paths the fake was asked for, in order.
func (f *Fake) Paths() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.paths...)
}

func (f *Fake) saw(p string) { f.mu.Lock(); f.paths = append(f.paths, p); f.mu.Unlock() }

func (f *Fake) find(name string) (Model, bool) {
	for _, m := range f.Models() {
		if m.Name == name || m.Name == name+":latest" {
			return m, true
		}
	}
	return Model{}, false
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
