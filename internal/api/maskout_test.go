package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// SB-5102: the API's JSON and text bodies are masked, a new token and the metrics pass as
// they are, other types are left alone, and each masked response is counted.
func TestMaskOutMiddleware(t *testing.T) {
	key := "AKIA" + strings.Repeat("Q7", 8)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/x", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Length", "999")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"text":"card 4111 1111 1111 1111 key ` + key + `"}`))
	})
	mux.HandleFunc("GET /v1/csv", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/csv")
		_, _ = w.Write([]byte("a,b\n" + key + ",1\n"))
	})
	for _, p := range []string{"POST /v1/tokens", "GET /metrics", "GET /app.js"} {
		mux.HandleFunc(p, func(w http.ResponseWriter, _ *http.Request) {
			if strings.HasSuffix(p, ".js") {
				w.Header().Set("Content-Type", "text/javascript")
			} else {
				w.Header().Set("Content-Type", "application/json")
			}
			_, _ = w.Write([]byte(`{"token":"` + key + `"}`))
		})
	}
	masked := 0
	h := MaskOut(mux, func(_ *http.Request, n int) { masked += n })
	get := func(method, path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
		return rec
	}
	rec := get("GET", "/v1/x")
	if b := rec.Body.String(); rec.Code != http.StatusCreated || strings.Contains(b, key) || strings.Contains(b, "4111 1111 1111 1111") || rec.Header().Get("Content-Length") != "" {
		t.Fatalf("json: %d %q %v", rec.Code, b, rec.Header())
	}
	if b := get("GET", "/v1/csv").Body.String(); strings.Contains(b, key) || !strings.HasPrefix(b, "a,b\n") {
		t.Fatalf("csv: %q", b)
	}
	if masked != 2 {
		t.Fatalf("masked %d", masked)
	}
	for _, c := range [][2]string{{"POST", "/v1/tokens"}, {"GET", "/metrics"}, {"GET", "/app.js"}} {
		if b := get(c[0], c[1]).Body.String(); !strings.Contains(b, key) {
			t.Fatalf("%s %s was masked: %q", c[0], c[1], b)
		}
	}
}

// SB-6401: a stream isn't held whole: each event's data is masked as it is written and
// flushed, and the masks are counted.
func TestMaskOutStreams(t *testing.T) {
	key := "AKIA" + strings.Repeat("Q7", 8)
	flushed := 0
	h := MaskOut(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("event: step\ndata: {\"step\":\"sources\",\"sources\":[{\"lines\":\"key " + key + "\"}]}\n\n"))
		w.(http.Flusher).Flush()
		flushed++
		_, _ = w.Write([]byte("event: answer\ndata: {\"trace\":\"tr_1\"}\n\n"))
	}), func(_ *http.Request, n int) { flushed += 10 * n })
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/v1/ask", nil)
	req.Header.Set("Accept", "text/event-stream")
	h.ServeHTTP(rec, req)
	b := rec.Body.String()
	if strings.Contains(b, key) || !strings.Contains(b, "event: step\ndata: {") || !strings.Contains(b, "event: answer\ndata: {\"trace\":\"tr_1\"}\n\n") || !rec.Flushed || flushed != 11 {
		t.Fatalf("%q flushed=%v %d", b, rec.Flushed, flushed)
	}
}
