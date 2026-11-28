package rerank_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/second-brain/internal/adapters/model/rerank"
)

// A llama.cpp-shaped server (results) and a provider-shaped one (data) both score every
// passage in its own order; a refusal is an Error by status; a server that skips or repeats
// a passage is an error, never a guess.
func TestRerank(t *testing.T) {
	var got map[string]any
	reply := `{"results":[{"index":1,"relevance_score":0.9},{"index":0,"relevance_score":0.1}]}`
	status := http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/rerank" || r.Header.Get("Authorization") != "Bearer k" {
			http.Error(w, "no", http.StatusNotFound)
			return
		}
		_ = json.NewDecoder(r.Body).Decode(&got)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(reply))
	}))
	defer srv.Close()
	c := rerank.Client{Base: srv.URL + "/v1/", Model: "bge-reranker-v2-m3", Key: func(context.Context) (string, error) { return "k", nil }}
	s, err := c.Rerank(context.Background(), "refund window", []string{"lunch menu", "refunds within 30 days"})
	if err != nil || len(s) != 2 || s[0] != 0.1 || s[1] != 0.9 {
		t.Fatalf("%v %v", s, err)
	}
	if got["query"] != "refund window" || got["model"] != "bge-reranker-v2-m3" || len(got["documents"].([]any)) != 2 {
		t.Fatalf("sent %v", got)
	}
	reply = `{"data":[{"index":0,"relevance_score":0.7},{"index":1,"relevance_score":0.2}]}`
	if s, err := c.Rerank(context.Background(), "q", []string{"a", "b"}); err != nil || s[0] != 0.7 {
		t.Fatalf("data shape: %v %v", s, err)
	}
	for _, bad := range []string{`{"results":[{"index":0,"relevance_score":0.7}]}`, `{"results":[{"index":0,"relevance_score":1},{"index":0,"relevance_score":1}]}`, `{"results":[{"index":5,"relevance_score":1},{"index":0,"relevance_score":1}]}`} {
		reply = bad
		if _, err := c.Rerank(context.Background(), "q", []string{"a", "b"}); err == nil {
			t.Fatalf("%s accepted", bad)
		}
	}
	status = http.StatusTooManyRequests
	var e rerank.Error
	if _, err := c.Rerank(context.Background(), "q", []string{"a"}); !errors.As(err, &e) || e.HTTPStatus() != 429 {
		t.Fatalf("refusal: %v", err)
	}
}
