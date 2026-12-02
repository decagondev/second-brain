package main

import (
	"encoding/json"
	"html/template"
	"net"
	"net/http"
	"os"
)

// The sign-in picker (sb-models(7), make local; SB-9206): the seeded people with what they
// do, so whoever is trying the system signs in as anyone with one click. It is part of this
// development IdP only, which has no passwords, and answers only requests from loopback.

type person struct {
	User, Email, Name, Role string
	Groups                  []string
}

var pickPage = template.Must(template.New("pick").Parse(`<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>Sign in as</title>
<style>body{font:16px/1.5 system-ui,sans-serif;max-width:36rem;margin:2rem auto;padding:0 1rem}
button{display:block;width:100%;text-align:left;padding:.75rem 1rem;margin:.5rem 0;border:1px solid #888;border-radius:.5rem;background:none;font:inherit;cursor:pointer}
small{display:block;color:#666}</style></head>
<body><h1>Sign in as</h1><p>A development sign-in with no passwords, for this machine only.</p>
<form method="post" action="/dev/pick">{{range .}}<button name="user" value="{{.User}}">{{.Name}} <small>{{.Role}}</small></button>{{end}}</form>
</body></html>`))

// loopback says the request came from this machine.
func loopback(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	ip := net.ParseIP(host)
	return err == nil && ip != nil && ip.IsLoopback()
}

// picker serves GET and POST /dev/pick: the people in peopleFile, signed in by their ids in
// idsFile (written by sb local seed), then sent to cell's /login.
func picker(peopleFile, idsFile, cell string, set func(id string)) http.Handler {
	read := func() ([]person, map[string]string, error) {
		var people []person
		ids := map[string]string{}
		b, err := os.ReadFile(peopleFile)
		if err != nil {
			return nil, nil, err
		}
		if err := json.Unmarshal(b, &people); err != nil {
			return nil, nil, err
		}
		if b, err := os.ReadFile(idsFile); err == nil {
			var s struct{ Users map[string]string }
			if json.Unmarshal(b, &s) == nil {
				ids = s.Users
			}
		}
		return people, ids, nil
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !loopback(r) {
			http.Error(w, "the picker answers this machine only", http.StatusForbidden)
			return
		}
		people, ids, err := read()
		if err != nil {
			http.Error(w, "no people to pick from", http.StatusInternalServerError)
			return
		}
		switch r.Method {
		case http.MethodGet:
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_ = pickPage.Execute(w, people)
		case http.MethodPost:
			id, ok := ids[r.FormValue("user")]
			if !ok || !userRe.MatchString(id) {
				http.Error(w, "that person isn't seeded yet: make local-seed", http.StatusBadRequest)
				return
			}
			set(id)
			http.Redirect(w, r, cell+"/login", http.StatusSeeOther)
		default:
			http.Error(w, "GET or POST", http.StatusMethodNotAllowed)
		}
	})
}
