package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// SB-9206: the picker lists the seeded people, signs in the one picked and sends them to
// the cell; it answers loopback only.
func TestPicker(t *testing.T) {
	dir := t.TempDir()
	people := filepath.Join(dir, "people.json")
	ids := filepath.Join(dir, "ids.json")
	_ = os.WriteFile(people, []byte(`[{"user":"noor","email":"noor@acme.example","name":"Noor","role":"a new joiner"}]`), 0o600)
	_ = os.WriteFile(ids, []byte(`{"users":{"noor":"usr_n00r"}}`), 0o600)
	var signed string
	h := picker(people, ids, "http://localhost:8080", func(id string) { signed = id })

	req := httptest.NewRequest("GET", "/dev/pick", nil)
	req.RemoteAddr = "127.0.0.1:5555"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Noor") || !strings.Contains(rec.Body.String(), "a new joiner") {
		t.Fatalf("page: %d %s", rec.Code, rec.Body)
	}
	req = httptest.NewRequest("POST", "/dev/pick", strings.NewReader(url.Values{"user": {"noor"}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.RemoteAddr = "[::1]:5555"
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "http://localhost:8080/login" || signed != "usr_n00r" {
		t.Fatalf("pick: %d %v %q", rec.Code, rec.Header(), signed)
	}
	req = httptest.NewRequest("GET", "/dev/pick", nil)
	req.RemoteAddr = "192.168.1.20:5555"
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("non-loopback: %d", rec.Code)
	}
}
