// Command devidp is a development OIDC identity provider for a local cell (`make cell`,
// SB-1508). It signs in whichever directory user it is told to, with no password, so it
// listens on loopback only and must never front a real cell:
//
//	go run ./tools/devidp --listen 127.0.0.1:8081 --tenant acme-logistics --client sb-acme-logistics --secret-file FILE
//
// `POST /dev/user?id=usr_…` changes who signs in next. With --people, `/dev/pick` lists the
// seeded people of make local to sign in as (SB-9206), to loopback only.
package main

import (
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"

	"example.com/second-brain/internal/adapters/oidc/oidctest"
)

var userRe = regexp.MustCompile(`^usr_[A-Za-z0-9_]{1,64}$`)

func main() {
	listen := flag.String("listen", "127.0.0.1:8081", "loopback address to listen on")
	tenant := flag.String("tenant", "", "the tenant whose users sign in")
	client := flag.String("client", "", "the cell's OIDC client id")
	secretFile := flag.String("secret-file", "", "a file holding the client secret (the cell reads the same from its vault)")
	user := flag.String("user", "usr_dev", "who signs in until /dev/user changes it")
	issuer := flag.String("issuer", "", "the issuer URL, when it isn't http://LISTEN (a container's published name)")
	people := flag.String("people", "", "the seeded people (examples/local/people.json) for the picker at /dev/pick (SB-9206)")
	ids := flag.String("ids", "", "their ids, written by sb local seed")
	cell := flag.String("cell", "", "the cell's address, where the picker sends whoever signs in")
	demo := flag.Bool("demo", false, "allow a non-loopback address, for a demo container whose port is published on loopback only (sb-selfhost(7))")
	flag.Parse()
	host, _, err := net.SplitHostPort(*listen)
	if err != nil || (!*demo && host != "127.0.0.1" && host != "localhost" && host != "::1") {
		fmt.Fprintln(os.Stderr, "devidp: --listen must be a loopback address; this IdP has no passwords (--demo only in a demo container)")
		os.Exit(2)
	}
	if *demo {
		fmt.Fprintln(os.Stderr, "devidp: DEMO MODE: anyone who reaches this address signs in with no password; never front a real cell")
	}
	secret, err := os.ReadFile(*secretFile)
	if err != nil || *tenant == "" || *client == "" {
		fmt.Fprintln(os.Stderr, "devidp: --tenant, --client and a readable --secret-file are required")
		os.Exit(2)
	}
	iss := *issuer
	if iss == "" {
		iss = "http://" + *listen
	}
	idp := oidctest.NewAt(*tenant, *client, strings.TrimSpace(string(secret)), iss)
	idp.User = *user
	mux := http.NewServeMux()
	mux.Handle("/", idp.Handler())
	mux.HandleFunc("POST /dev/user", func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("id")
		if !userRe.MatchString(id) {
			http.Error(w, "id must be usr_…", http.StatusBadRequest)
			return
		}
		idp.User = id
		_, _ = fmt.Fprintln(w, "next sign-in:", id)
	})
	if *people != "" && !*demo { // never on a demo container, whose port others may reach
		mux.Handle("/dev/pick", picker(*people, *ids, strings.TrimRight(*cell, "/"), func(id string) { idp.User = id }))
	}
	srv := &http.Server{Addr: *listen, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	fmt.Fprintln(os.Stderr, "devidp: issuer", idp.Issuer())
	if err := srv.ListenAndServe(); err != nil {
		fmt.Fprintln(os.Stderr, "devidp:", err)
		os.Exit(1)
	}
}
