// Package rerank scores passages against a query (SB-6302; sb-cell(5), model.rerank): a
// llama.cpp server started with --reranking (the rerank profile on a self-hosted box) or a
// provider's rerank endpoint of the same shape (POST {base}/rerank with model, query and
// documents, answering results or data of index and relevance_score). Standard library only.
package rerank

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"example.com/second-brain/internal/core/ports"
)

// Client is one rerank provider.
type Client struct {
	Base  string // http://model-rerank:8080/v1, or https://api.example/v1
	Model string
	// Key is the provider's key at call time; nil, or "", sends none (a server on the box).
	Key  func(ctx context.Context) (string, error)
	HTTP *http.Client
}

var _ ports.Reranker = Client{}

// Error is a provider's refusal by status, never its body.
type Error struct{ Status int }

func (e Error) Error() string { return fmt.Sprintf("rerank: HTTP %d", e.Status) }

// HTTPStatus implements ports.StatusError.
func (e Error) HTTPStatus() int { return e.Status }

type scored struct {
	Index int     `json:"index"`
	Score float64 `json:"relevance_score"`
}

// MaxPassageRunes is the most characters of one passage sent.
const MaxPassageRunes = 2000

// Rerank implements ports.Reranker.
func (c Client) Rerank(ctx context.Context, query string, passages []string) ([]float64, error) {
	if len(passages) == 0 {
		return nil, nil
	}
	docs := make([]string, len(passages))
	for i, p := range passages {
		if rs := []rune(p); len(rs) > MaxPassageRunes {
			p = string(rs[:MaxPassageRunes])
		}
		docs[i] = p
	}
	body, err := json.Marshal(map[string]any{"model": c.Model, "query": query, "documents": docs, "top_n": len(docs)})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimSuffix(c.Base, "/")+"/rerank", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.Key != nil {
		k, err := c.Key(ctx)
		if err != nil {
			return nil, fmt.Errorf("rerank: key: %w", err)
		}
		if k != "" {
			req.Header.Set("Authorization", "Bearer "+k)
		}
	}
	hc := c.HTTP
	if hc == nil {
		hc = http.DefaultClient
	}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))
		return nil, Error{Status: resp.StatusCode}
	}
	var out struct {
		Results []scored `json:"results"`
		Data    []scored `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&out); err != nil {
		return nil, fmt.Errorf("rerank: %w", err)
	}
	rs := out.Results
	if len(rs) == 0 {
		rs = out.Data
	}
	scores := make([]float64, len(docs))
	seen := make([]bool, len(docs))
	for _, r := range rs {
		if r.Index < 0 || r.Index >= len(docs) || seen[r.Index] {
			return nil, fmt.Errorf("rerank: the provider answered index %d of %d", r.Index, len(docs))
		}
		seen[r.Index] = true
		scores[r.Index] = r.Score
	}
	for _, ok := range seen {
		if !ok {
			return nil, fmt.Errorf("rerank: the provider didn't score every passage")
		}
	}
	return scores, nil
}
