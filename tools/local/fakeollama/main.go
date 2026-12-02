// Command fakeollama serves the recorded Ollama fake (ollamatest; SB-9103) on a fixed
// loopback address, for the local runbook's run in CI (tools/check/runbook_run.py,
// SB-9204): glm-5.2:cloud, llama3.1:8b, gemma2:9b and nomic-embed-text, answering every
// chat with the same reply.
//
//	go run ./tools/local/fakeollama --listen 127.0.0.1:11998
package main

import (
	"flag"
	"fmt"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"time"

	"example.com/second-brain/internal/adapters/model/ollama/ollamatest"
)

func main() {
	listen := flag.String("listen", "127.0.0.1:11998", "loopback address to listen on")
	reply := flag.String("reply", `{"claims":[{"text":"ok","cites":["C1"]}]}`, "what every chat answers")
	flag.Parse()
	if host, _, err := net.SplitHostPort(*listen); err != nil || !net.ParseIP(host).IsLoopback() {
		fmt.Fprintln(os.Stderr, "fakeollama: --listen must be a loopback address")
		os.Exit(2)
	}
	f := ollamatest.New(*reply)
	u, _ := url.Parse(f.URL)
	srv := &http.Server{Addr: *listen, Handler: httputil.NewSingleHostReverseProxy(u), ReadHeaderTimeout: 10 * time.Second}
	fmt.Fprintln(os.Stderr, "fakeollama: listening on", *listen)
	err := srv.ListenAndServe()
	f.Close()
	fmt.Fprintln(os.Stderr, "fakeollama:", err)
	os.Exit(1)
}
