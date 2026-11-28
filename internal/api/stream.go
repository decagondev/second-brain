package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/ingest"
	"example.com/second-brain/internal/core/tenancy"
	"example.com/second-brain/internal/errs"
)

// Streaming an answer (sb-ask(3), Streaming; SB-6401, SB-6402): POST /v1/ask with
// Accept: text/event-stream answers with server-sent events. Each step is an event "step"
// with its JSON (ask.Step); the answer is one event "answer" with the same body as without
// the stream, after the citation check; a failure is one event "error" with the error body.
// No step carries the answer's text (LAW-34). Closing the stream stops the answer: the
// model call is cancelled and the trace is marked stopped (SB-6402).

// wantsStream says a request asked for the stream.
func wantsStream(r *http.Request) bool {
	return strings.Contains(r.Header.Get("Accept"), "text/event-stream")
}

// streamAsk answers req as server-sent events.
func (h Ask) streamAsk(w http.ResponseWriter, r *http.Request, s tenancy.Scope, req ask.Request) {
	fl, ok := w.(http.Flusher)
	if !ok {
		h.fail(w, "", errs.New(errs.EUNAVAIL, "This connection can't stream; ask without Accept: text/event-stream."))
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	send := func(event string, v any) {
		b, err := json.Marshal(v)
		if err != nil {
			return
		}
		var buf bytes.Buffer
		buf.WriteString("event: " + event + "\ndata: ")
		buf.Write(b)
		buf.WriteString("\n\n")
		_, _ = w.Write(buf.Bytes())
		fl.Flush()
	}
	ctx := ask.WithProgress(r.Context(), func(st ask.Step) { send("step", st) })
	resp, err := h.Agent.Ask(ctx, s, req)
	if errors.Is(err, ask.ErrStopped) || r.Context().Err() != nil {
		return // the asker closed the stream: nothing more to send
	}
	if err != nil {
		e := mapErr(err)
		var over *ask.RateError
		if errors.As(err, &over) {
			e = errs.New(errs.ERATE, "You're asking faster than the cell allows; try again in a moment.")
		}
		send("error", map[string]any{"error": map[string]string{"code": string(e.Code), "message": e.Msg, "remedy": errs.Remedy(e.Code)}})
		return
	}
	send("answer", resp)
}

// streamMasker masks each event's data as it is written (SB-5102, LAW-07): a stream can't be
// held whole like other responses, so every event is masked on its own, then flushed.
type streamMasker struct {
	w      http.ResponseWriter
	masked func(n int)
}

func (m streamMasker) Header() http.Header  { return m.w.Header() }
func (m streamMasker) WriteHeader(code int) { m.w.WriteHeader(code) }
func (m streamMasker) Flush()               { flush(m.w) }
func (m streamMasker) Write(p []byte) (int, error) {
	var out bytes.Buffer
	for _, line := range bytes.SplitAfter(p, []byte("\n")) {
		if rest, ok := bytes.CutPrefix(line, []byte("data: ")); ok {
			body := bytes.TrimRight(rest, "\n")
			masked, n := ingest.MaskJSON(body)
			if n > 0 && m.masked != nil {
				m.masked(n)
			}
			out.WriteString("data: ")
			out.Write(masked)
			out.Write(rest[len(body):])
			continue
		}
		out.Write(line)
	}
	if _, err := m.w.Write(out.Bytes()); err != nil {
		return 0, err
	}
	return len(p), nil
}

func flush(w http.ResponseWriter) {
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
}
