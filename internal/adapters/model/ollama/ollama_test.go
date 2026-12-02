package ollama_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"example.com/second-brain/internal/adapters/model/ollama"
	"example.com/second-brain/internal/adapters/model/ollama/ollamatest"
)

// SB-9103: the probe knows a cloud model from a local one, the embedder's size, and names
// the pull command for a model that isn't there.
func TestProbe(t *testing.T) {
	f := ollamatest.New("ok")
	defer f.Close()
	ctx := context.Background()
	p := ollama.Probe{Base: f.URL + "/v1"}
	if v, err := p.Version(ctx); err != nil || v != "0.40.17" {
		t.Fatalf("version %q %v", v, err)
	}
	glm, err := p.Show(ctx, "glm-5.2:cloud")
	if err != nil || !glm.Remote || glm.RemoteHost != "https://ollama.com:443" || !glm.Can("thinking") || glm.Context != 1000000 {
		t.Fatalf("glm %+v %v", glm, err)
	}
	llama, err := p.Show(ctx, "llama3.1:8b")
	if err != nil || llama.Remote || llama.EmbedDim != 0 {
		t.Fatalf("llama %+v %v", llama, err)
	}
	emb, err := p.Show(ctx, "nomic-embed-text")
	if err != nil || emb.Remote || emb.EmbedDim != 768 || !emb.Can("embedding") {
		t.Fatalf("nomic %+v %v", emb, err)
	}
	_, err = p.Show(ctx, "qwen3:4b")
	if !errors.Is(err, ollama.ErrNotPulled) || !strings.Contains(err.Error(), "ollama pull qwen3:4b") {
		t.Fatalf("missing model: %v", err)
	}
	f.Close()
	if _, err := p.Version(ctx); !errors.Is(err, ollama.ErrDown) {
		t.Fatalf("down: %v", err)
	}
	if ollama.Root("http://h:11434/v1/") != "http://h:11434" || ollama.Root("http://h:11434") != "http://h:11434" {
		t.Fatal("root")
	}
}
