// Package openaicompat is the model adapter for any OpenAI-compatible chat completions
// endpoint (ADR-0019). Groq and OpenRouter reuse it with their own base URLs and headers.
package openaicompat

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"example.com/second-brain/internal/core/ports"
)

// Client calls POST {BaseURL}/chat/completions.
type Client struct {
	BaseURL string                                    // e.g. https://api.openai.com/v1
	Key     func(ctx context.Context) (string, error) // vault://tenants/T/model, at call time
	HTTP    *http.Client
	Headers map[string]string // extra headers (OpenRouter's attribution headers)
	Extra   map[string]any    // extra top-level body fields (OpenRouter's provider routing)
	// AuthHeader is the header the key goes in (Azure OpenAI's api-key); "" is
	// Authorization: Bearer (SB-9101).
	AuthHeader string
	// Query is added to every request's URL (Azure OpenAI's api-version=…).
	Query string
	// ThinkingOff are the body fields that turn a thinking model's reasoning off, sent on
	// every call that asks for no effort (SB-9104): reasoning_effort none on Ollama.
	ThinkingOff map[string]any
}

// message is the assistant's reply. A thinking model's reasoning arrives in Reasoning
// (Ollama, OpenRouter, vLLM), ReasoningContent (DeepSeek) or <think> tags in Content; it is
// read only to know a model thought, and never leaves the adapter (SB-9104).
type message struct {
	Role             string `json:"role"`
	Content          string `json:"content"`
	Reasoning        string `json:"reasoning,omitempty"`
	ReasoningContent string `json:"reasoning_content,omitempty"`
}

// outMessage is a message sent: its content a string, or parts with an image (SB-6101).
type outMessage struct {
	Role    string `json:"role"`
	Content any    `json:"content"`
}

type part struct {
	Type     string            `json:"type"`
	Text     string            `json:"text,omitempty"`
	ImageURL map[string]string `json:"image_url,omitempty"`
}

type request struct {
	Model          string            `json:"model"`
	Messages       []outMessage      `json:"messages"`
	MaxTokens      int               `json:"max_tokens,omitempty"`
	ResponseFormat map[string]string `json:"response_format,omitempty"`
	// ReasoningEffort is the deep tier's effort (SB-5704).
	ReasoningEffort string `json:"reasoning_effort,omitempty"`
}

type response struct {
	Choices []struct {
		Message      message `json:"message"`
		FinishReason string  `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens        int `json:"prompt_tokens"`
		PromptTokensDetails struct {
			CachedTokens int `json:"cached_tokens"`
		} `json:"prompt_tokens_details"`
		CompletionTokens int `json:"completion_tokens"`
	} `json:"usage"`
}

// body is the chat completions body of req, with Extra merged in.
func (c Client) body(req ports.ModelRequest) ([]byte, error) {
	body := request{Model: req.Model, MaxTokens: req.MaxTokens, ReasoningEffort: req.Effort}
	if req.System != "" {
		body.Messages = append(body.Messages, outMessage{Role: "system", Content: req.System})
	}
	for _, m := range req.Messages {
		if m.Image == nil {
			body.Messages = append(body.Messages, outMessage{Role: m.Role, Content: m.Content})
			continue
		}
		url := "data:" + m.Image.MIME + ";base64," + base64.StdEncoding.EncodeToString(m.Image.Data)
		body.Messages = append(body.Messages, outMessage{Role: m.Role, Content: []part{{Type: "image_url", ImageURL: map[string]string{"url": url}}, {Type: "text", Text: m.Content}}})
	}
	if req.JSON {
		body.ResponseFormat = map[string]string{"type": "json_object"}
	}
	b, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	extra := c.Extra
	if req.Effort == "" && len(c.ThinkingOff) > 0 { // SB-9104: thinking off unless a tier asks
		extra = merged(c.ThinkingOff, c.Extra)
	}
	if len(extra) > 0 {
		var m map[string]any
		_ = json.Unmarshal(b, &m)
		for k, v := range extra {
			if _, taken := m[k]; !taken {
				m[k] = v
			}
		}
		if b, err = json.Marshal(m); err != nil {
			return nil, err
		}
	}
	return b, nil
}

func merged(a, b map[string]any) map[string]any {
	out := make(map[string]any, len(a)+len(b))
	for k, v := range a {
		out[k] = v
	}
	for k, v := range b {
		out[k] = v
	}
	return out
}

// retryAfter is how long a 429 says to wait: Retry-After in seconds, or OpenAI's
// x-ratelimit-reset-requests and -tokens (1s, 6m0s, 120ms), the longer of them; at most a
// minute.
func retryAfter(h http.Header) time.Duration {
	var d time.Duration
	if s, err := strconv.Atoi(strings.TrimSpace(h.Get("Retry-After"))); err == nil && s > 0 {
		d = time.Duration(s) * time.Second
	}
	for _, k := range []string{"x-ratelimit-reset-requests", "x-ratelimit-reset-tokens"} {
		if v, err := time.ParseDuration(strings.TrimSpace(h.Get(k))); err == nil && v > d {
			d = v
		}
	}
	return min(d, time.Minute)
}

// Complete implements ports.Model. A thinking model that spent its whole budget thinking
// and answered nothing is asked once more with thinking off and twice the budget (SB-9104);
// the cost of both calls is counted.
func (c Client) Complete(ctx context.Context, req ports.ModelRequest) (ports.ModelResponse, error) {
	resp, starved, err := c.complete(ctx, req)
	if errors.Is(err, ports.ErrKeyRefused) { // SB-9305: a rotated key is read again once
		resp, starved, err = c.complete(ctx, req)
	}
	if err != nil || !starved {
		return resp, err
	}
	again := req
	again.Effort = ""
	if again.MaxTokens = 2 * req.MaxTokens; again.MaxTokens == 0 {
		again.MaxTokens = 2048
	}
	retry := c
	retry.ThinkingOff = map[string]any{"reasoning_effort": "none"}
	resp2, _, err := retry.complete(ctx, again)
	resp2.Usage.Input += resp.Usage.Input
	resp2.Usage.Output += resp.Usage.Output
	resp2.Usage.Cached += resp.Usage.Cached
	return resp2, err
}

func (c Client) complete(ctx context.Context, req ports.ModelRequest) (ports.ModelResponse, bool, error) {
	b, err := c.body(req)
	if err != nil {
		return ports.ModelResponse{}, false, err
	}
	key, err := c.Key(ctx)
	if err != nil {
		return ports.ModelResponse{}, false, fmt.Errorf("%w: model key: %v", ports.ErrModelDown, err)
	}
	u := strings.TrimRight(c.BaseURL, "/") + "/chat/completions"
	if c.Query != "" {
		u += "?" + c.Query
	}
	hr, err := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(b))
	if err != nil {
		return ports.ModelResponse{}, false, err
	}
	switch {
	case key == "": // a keyless server on the machine (SB-9101)
	case c.AuthHeader != "":
		hr.Header.Set(c.AuthHeader, key)
	default:
		hr.Header.Set("Authorization", "Bearer "+key)
	}
	hr.Header.Set("Content-Type", "application/json")
	for k, v := range c.Headers {
		hr.Header.Set(k, v)
	}
	var out response
	if err := Do(c.HTTP, hr, &out); err != nil {
		return ports.ModelResponse{}, false, err
	}
	return out.model()
}

// model is the reply with any reasoning dropped (SB-9104), and whether the model starved:
// it stopped on length having thought and answered nothing.
func (out response) model() (ports.ModelResponse, bool, error) {
	if len(out.Choices) == 0 {
		return ports.ModelResponse{}, false, fmt.Errorf("%w: no choices in the response", ports.ErrModelDown)
	}
	ch := out.Choices[0]
	text, tagged := StripThinking(ch.Message.Content)
	thought := tagged || ch.Message.Reasoning != "" || ch.Message.ReasoningContent != ""
	starved := strings.TrimSpace(text) == "" && thought && ch.FinishReason == "length"
	return ports.ModelResponse{Text: text,
		Usage: ports.Usage{Input: out.Usage.PromptTokens, Output: out.Usage.CompletionTokens, Cached: out.Usage.PromptTokensDetails.CachedTokens}}, starved, nil // SB-5605: providers cache a long stable prefix themselves
}

// StripThinking drops <think>…</think> blocks from a reply (SB-9104), and an unclosed one
// to the end, and says whether there was any.
func StripThinking(s string) (string, bool) {
	found := false
	for {
		i := strings.Index(s, "<think>")
		if i < 0 {
			break
		}
		found = true
		j := strings.Index(s[i:], "</think>")
		if j < 0 {
			s = s[:i]
			break
		}
		s = s[:i] + s[i+j+len("</think>"):]
	}
	if !found {
		return s, false
	}
	return strings.TrimSpace(s), true
}

// Do sends hr and decodes a 2xx JSON body into out. 429 is ErrRateLimited; any other
// failure is ErrModelDown. Error text never includes the request (it may hold the key).
func Do(client *http.Client, hr *http.Request, out any) error {
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(hr)
	if err != nil {
		return fmt.Errorf("%w: %v", ports.ErrModelDown, err)
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return fmt.Errorf("%w: %v", ports.ErrModelDown, err)
	}
	switch {
	case resp.StatusCode == http.StatusTooManyRequests:
		if after := retryAfter(resp.Header); after > 0 { // SB-9305: the provider says how long
			return ports.RateLimitError{After: after}
		}
		return ports.ErrRateLimited
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return fmt.Errorf("%w (HTTP %d)", ports.ErrKeyRefused, resp.StatusCode)
	case resp.StatusCode/100 != 2:
		return fmt.Errorf("%w: HTTP %d", ports.ErrModelDown, resp.StatusCode)
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("%w: bad response: %v", ports.ErrModelDown, err)
	}
	return nil
}
