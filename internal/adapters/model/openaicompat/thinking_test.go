package openaicompat

import (
	"context"
	"strings"
	"testing"

	"example.com/second-brain/internal/adapters/model/modeltest"
	"example.com/second-brain/internal/core/ports"
)

// SB-9104: a thinking model's reasoning never leaves the adapter, in any of the forms
// providers send it, and thinking is turned off unless a tier asks for an effort.
func TestThinkingIsDropped(t *testing.T) {
	ctx := context.Background()
	const thought = "SECRET-REASONING the user wants a refund limit"
	req := ports.ModelRequest{Messages: []ports.Message{{Role: "user", Content: "q"}}}
	for _, form := range []string{"reasoning", "reasoning_content", "tags"} {
		f := modeltest.New("k", "The limit is 500.")
		f.Think(form, thought)
		c := Client{BaseURL: f.URL, Key: func(context.Context) (string, error) { return "k", nil }, HTTP: f.Client(),
			ThinkingOff: map[string]any{"reasoning_effort": "none"}}
		resp, err := c.Complete(ctx, req)
		f.Close()
		if err != nil || resp.Text != "The limit is 500." || strings.Contains(resp.Text, "SECRET") {
			t.Fatalf("%s: %q %v", form, resp.Text, err)
		}
		if b := f.Bodies()[0]; !strings.Contains(b, `"reasoning_effort":"none"`) {
			t.Errorf("%s: thinking wasn't turned off: %s", form, b)
		}
	}
	// A tier's effort wins over thinking off.
	f := modeltest.New("k", "ok")
	defer f.Close()
	c := Client{BaseURL: f.URL, Key: func(context.Context) (string, error) { return "k", nil }, HTTP: f.Client(),
		ThinkingOff: map[string]any{"reasoning_effort": "none"}}
	deep := req
	deep.Effort = "high"
	if _, err := c.Complete(ctx, deep); err != nil || !strings.Contains(f.Bodies()[0], `"reasoning_effort":"high"`) {
		t.Fatalf("deep: %v %s", err, f.Bodies()[0])
	}
}

// SB-9104: a model that spent its budget thinking is asked once more with thinking off
// and twice the budget, and both calls are costed.
func TestStarvedAnswerIsRetried(t *testing.T) {
	f := modeltest.New("k", "The dock opens at seven.")
	defer f.Close()
	f.Think("starve", "thinking and thinking")
	c := Client{BaseURL: f.URL, Key: func(context.Context) (string, error) { return "k", nil }, HTTP: f.Client()}
	resp, err := c.Complete(context.Background(), ports.ModelRequest{MaxTokens: 100, Messages: []ports.Message{{Role: "user", Content: "q"}}})
	if err != nil || resp.Text != "The dock opens at seven." {
		t.Fatalf("%q %v", resp.Text, err)
	}
	b := f.Bodies()
	if len(b) != 2 || !strings.Contains(b[1], `"max_tokens":200`) || !strings.Contains(b[1], `"reasoning_effort":"none"`) || strings.Contains(b[0], "reasoning_effort") {
		t.Fatalf("calls: %v", b)
	}
	if resp.Usage.Input < 2 {
		t.Fatalf("both calls should be costed: %+v", resp.Usage)
	}
}

func TestStripThinking(t *testing.T) {
	for in, want := range map[string]string{
		"plain":                               "plain",
		"<think>a</think>\nanswer":            "answer",
		"x<think>a</think>y<think>b</think>z": "xyz",
		"<think>never closed":                 "",
	} {
		if got, _ := StripThinking(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}

// SB-9101: Azure OpenAI's key goes in api-key with an api-version query; a keyless server
// on the machine gets no Authorization header at all.
func TestAuthHeaderAndQuery(t *testing.T) {
	f := modeltest.New("az-key", "ok")
	defer f.Close()
	c := Client{BaseURL: f.URL + "/openai/deployments/d1", Key: func(context.Context) (string, error) { return "az-key", nil }, HTTP: f.Client(),
		AuthHeader: "api-key", Query: "api-version=2024-10-21"}
	if _, err := c.Complete(context.Background(), ports.ModelRequest{Messages: []ports.Message{{Role: "user", Content: "q"}}}); err != nil {
		t.Fatal(err)
	}
	h := f.Headers()[0]
	if h.Get("api-key") != "az-key" || h.Get("Authorization") != "" {
		t.Fatalf("headers %v", h)
	}
	g := modeltest.New("", "ok")
	defer g.Close()
	k := Client{BaseURL: g.URL, Key: func(context.Context) (string, error) { return "", nil }, HTTP: g.Client()}
	if _, err := k.Complete(context.Background(), ports.ModelRequest{Messages: []ports.Message{{Role: "user", Content: "q"}}}); err != nil || g.Headers()[0].Get("Authorization") != "" {
		t.Fatalf("keyless: %v %v", err, g.Headers())
	}
}
