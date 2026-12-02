package api

import (
	"context"
	"errors"
	"html"
	"net"
	"net/http"
	"strings"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/tenancy"
	"example.com/second-brain/internal/errs"
)

// Help is the help page (sb-api(3), The help page; SB-8701 to SB-8704): no sign-in, answers
// only from knowledge cleared for customers. Mounted on the cell's public mux; a cell with
// no help block answers 404 everywhere here.
type Help struct {
	Service ask.Stewards
	Release string
	NewID   func(prefix string) string
	// BehindProxy takes the client's address from the last X-Forwarded-For entry, as the
	// bundled IdP does; otherwise the connection's.
	BehindProxy bool
}

// HelpCSP is the help page's policy: like the UI's, but a company's site may frame it.
const HelpCSP = "default-src 'self'; base-uri 'none'; form-action 'self'; object-src 'none'"

// Register mounts the help page on the public mux.
func (h Help) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /help", h.page)
	mux.HandleFunc("GET /help/help.js", h.script)
	mux.HandleFunc("GET /help/widget.js", h.widget)
	mux.HandleFunc("POST /v1/help/ask", h.ask)
	mux.HandleFunc("POST /v1/help/person", h.person)
	mux.HandleFunc("GET /v1/help/requests", h.requests)
}

func (h Help) out() Ask { return Ask{Release: h.Release, NewID: h.NewID} }

func (h Help) on() (ask.HelpConfig, bool) {
	if h.Service.Help == nil {
		return ask.HelpConfig{}, false
	}
	c := h.Service.Help()
	return c, len(c.Spaces) > 0
}

// addr is the asker's address, for the help page's limits only; never kept.
func (h Help) addr(r *http.Request) string {
	if h.BehindProxy {
		if xff := r.Header.Values("X-Forwarded-For"); len(xff) > 0 {
			parts := strings.Split(xff[len(xff)-1], ",")
			if a := strings.TrimSpace(parts[len(parts)-1]); a != "" {
				return a
			}
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (h Help) fail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ask.ErrHelpOff):
		h.out().fail(w, "", errs.New(errs.ENOTSUP, "This cell has no help page."))
	case errors.Is(err, ask.ErrRate):
		w.Header().Set("Retry-After", "60")
		h.out().fail(w, "", errs.New(errs.ERATE, "Too many questions from here this minute; try again in a minute."))
	case errors.Is(err, ask.ErrBadLink):
		h.out().fail(w, "", errs.New(errs.EPERM, "That link has ended or isn't valid. Ask us for a new one."))
	default:
		h.out().fail(w, "", mapErr(err))
	}
}

func (h Help) headers(w http.ResponseWriter) {
	hd := w.Header()
	hd.Set("Content-Security-Policy", HelpCSP)
	hd.Set("X-Content-Type-Options", "nosniff")
	hd.Set("Referrer-Policy", "no-referrer")
	hd.Set("Cache-Control", "no-store")
}

func (h Help) page(w http.ResponseWriter, r *http.Request) {
	c, ok := h.on()
	if !ok {
		http.NotFound(w, r)
		return
	}
	title := c.Title
	if title == "" {
		title = "Help"
	}
	h.headers(w)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(strings.ReplaceAll(helpPage, "{{TITLE}}", html.EscapeString(title))))
}

func (h Help) script(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.on(); !ok {
		http.NotFound(w, r)
		return
	}
	h.headers(w)
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	_, _ = w.Write([]byte(helpScript))
}

// widget is the embeddable script: it opens the cell's help page in a frame on the
// company's own site.
func (h Help) widget(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.on(); !ok {
		http.NotFound(w, r)
		return
	}
	h.headers(w)
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	_, _ = w.Write([]byte(widgetScript))
}

func (h Help) ask(w http.ResponseWriter, r *http.Request) {
	var body ask.HelpRequest
	if !readJSON(r, &body) {
		h.out().fail(w, "", errs.New(errs.EINVAL, "The body must be JSON with a question."))
		return
	}
	out, err := h.Service.HelpAsk(r.Context(), h.addr(r), body)
	if err != nil {
		h.fail(w, err)
		return
	}
	h.headers(w)
	h.out().ok(w, "", out)
}

func (h Help) person(w http.ResponseWriter, r *http.Request) {
	var body ask.HelpPersonRequest
	if !readJSON(r, &body) {
		h.out().fail(w, "", errs.New(errs.EINVAL, "The body must be JSON with a question and an email, or a link."))
		return
	}
	out, err := h.Service.HelpHandover(r.Context(), h.addr(r), body)
	if err != nil {
		h.fail(w, err)
		return
	}
	h.headers(w)
	h.out().ok(w, "", out)
}

func (h Help) requests(w http.ResponseWriter, r *http.Request) {
	out, err := h.Service.HelpRequestsOf(r.Context(), r.URL.Query().Get("k"))
	if err != nil {
		h.fail(w, err)
		return
	}
	h.headers(w)
	h.out().ok(w, "", out)
}

// registerCustomers are the members' side of serving customers (SB-8702, SB-8705 to SB-8707).
func (h Questions) registerCustomers(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/spaces/{name}/customer-links", h.customerLink)
	mux.HandleFunc("DELETE /v1/spaces/{name}/customer-links/{id}", h.revokeLink)
	mux.HandleFunc("GET /v1/spaces/{name}/customers/served", h.served)
	mux.HandleFunc("POST /v1/spaces/{name}/customers/samples/{id}", h.decideSample)
	mux.HandleFunc("POST /v1/spaces/{name}/customers/slips", h.reportSlip)
}

func (h Questions) customerFail(w http.ResponseWriter, err error) {
	if errors.Is(err, ask.ErrHelpOff) {
		h.k().out().fail(w, "", errs.New(errs.ENOTSUP, "This cell has no help page, so it gives no customer links."))
		return
	}
	h.fail(w, err)
}

func (h Questions) customerLink(w http.ResponseWriter, r *http.Request) {
	serveJSON(h, w, r, "The body must be JSON with an account.", h.customerFail, func(ctx context.Context, s tenancy.Scope, body ask.CustomerLinkRequest) (ask.CustomerLinkView, error) {
		return h.Service.NewCustomerLink(ctx, s, r.PathValue("name"), body)
	})
}

func (h Questions) revokeLink(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	if err := h.Service.RevokeCustomerLink(r.Context(), s, r.PathValue("name"), r.PathValue("id")); err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", map[string]bool{"revoked": true})
}

func (h Questions) served(w http.ResponseWriter, r *http.Request) {
	s, ok := h.k().scope(w, r)
	if !ok {
		return
	}
	out, err := h.Service.Served(r.Context(), s, r.PathValue("name"))
	if err != nil {
		h.fail(w, err)
		return
	}
	h.k().out().ok(w, "", out)
}

func (h Questions) decideSample(w http.ResponseWriter, r *http.Request) {
	serveJSON(h, w, r, "The body must be JSON with ok.", h.fail, func(ctx context.Context, s tenancy.Scope, body ask.SampleDecision) (ask.ReplySample, error) {
		return h.Service.DecideSample(ctx, s, r.PathValue("name"), r.PathValue("id"), body)
	})
}

func (h Questions) reportSlip(w http.ResponseWriter, r *http.Request) {
	serveJSON(h, w, r, "The body must be JSON with grant and kind.", h.fail, func(ctx context.Context, s tenancy.Scope, body ask.SlipReport) (map[string]bool, error) {
		return map[string]bool{"paused": true}, h.Service.ReportSlip(ctx, s, r.PathValue("name"), body)
	})
}

// helpPage is the help page: no inline script or style, so the policy holds.
const helpPage = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{TITLE}}</title>
</head>
<body>
<main>
<h1>{{TITLE}}</h1>
<section id="requests" hidden></section>
<form id="ask">
<label for="q">Your question</label>
<textarea id="q" name="q" rows="3" maxlength="1000" required></textarea>
<button type="submit">Ask</button>
</form>
<div id="answer" aria-live="polite"></div>
<form id="person" hidden>
<p id="why"></p>
<label for="email">Your email</label>
<input id="email" name="email" type="email" autocomplete="email">
<button type="submit">Talk to a person</button>
</form>
<p id="promise" aria-live="polite"></p>
<p><small>Answers come only from what we've published for customers. Nothing you ask is kept.</small></p>
</main>
<script src="/help/help.js"></script>
</body>
</html>
`

// helpScript drives the page: the conversation stays in this tab for 30 minutes.
const helpScript = `(function () {
  "use strict";
  var k = new URLSearchParams(location.search).get("k") || "";
  var lang = (navigator.language || "en").slice(0, 2);
  if (["en","de","fr","es","it","nl"].indexOf(lang) < 0) lang = "";
  var earlier = [];
  try {
    var kept = JSON.parse(sessionStorage.getItem("sb-help") || "null");
    if (kept && Date.now() - kept.at < 30 * 60 * 1000) earlier = kept.earlier || [];
  } catch (e) {}
  function keep() { try { sessionStorage.setItem("sb-help", JSON.stringify({at: Date.now(), earlier: earlier.slice(-3)})); } catch (e) {} }
  function el(tag, text) { var e = document.createElement(tag); if (text) e.textContent = text; return e; }
  function post(path, body) {
    return fetch(path, {method: "POST", headers: {"Content-Type": "application/json"}, body: JSON.stringify(body)})
      .then(function (r) { return r.json(); });
  }
  if (k) {
    fetch("/v1/help/requests?k=" + encodeURIComponent(k)).then(function (r) { return r.json(); }).then(function (v) {
      if (v.error) return;
      var s = document.getElementById("requests");
      s.hidden = false;
      s.appendChild(el("h2", v.account));
      var ul = el("ul");
      (v.tickets || []).forEach(function (t) { ul.appendChild(el("li", t.title + " (" + t.age_days + " days)")); });
      (v.commitments || []).forEach(function (c) { ul.appendChild(el("li", c.sentence + ", due " + c.due.slice(0, 10) + " (" + c.state + ")")); });
      s.appendChild(ul);
      document.getElementById("email").parentNode.removeChild(document.getElementById("email"));
    });
  }
  var last = "";
  document.getElementById("ask").addEventListener("submit", function (ev) {
    ev.preventDefault();
    var q = document.getElementById("q").value.trim();
    if (!q) return;
    var out = document.getElementById("answer");
    out.textContent = "…";
    post("/v1/help/ask", {question: q, language: lang, earlier: earlier.slice(-3), link: k}).then(function (a) {
      out.textContent = "";
      if (a.error) { out.textContent = a.error.message; return; }
      if (a.text) out.appendChild(el("p", a.text));
      (a.claims || []).forEach(function (c) {
        var p = el("p", c.text + " ");
        c.cites.forEach(function (ct) {
          var s = el(ct.url ? "a" : "span", "[" + (ct.title || "source") + (ct.translated ? ", translated" : "") + "]");
          if (ct.url) s.href = ct.url;
          p.appendChild(s);
        });
        out.appendChild(p);
      });
      earlier.push(q); keep(); last = q;
      var f = document.getElementById("person");
      f.hidden = false;
      document.getElementById("why").textContent = a.person && a.person.first ? "A person can help with this." : "";
    });
  });
  document.getElementById("person").addEventListener("submit", function (ev) {
    ev.preventDefault();
    var e = document.getElementById("email");
    post("/v1/help/person", {question: last, earlier: earlier.slice(-4, -1), email: e ? e.value : "", link: k, language: lang}).then(function (p) {
      document.getElementById("promise").textContent = p.error ? p.error.message : p.text;
    });
  });
})();
`

// widgetScript puts the help page in a frame on the company's own site.
const widgetScript = `(function () {
  "use strict";
  var me = document.currentScript;
  var base = me ? new URL(me.src).origin : "";
  var f = document.createElement("iframe");
  f.src = base + "/help";
  f.title = "Help";
  f.style.cssText = "width:360px;height:520px;border:1px solid #ccc;border-radius:8px";
  (me && me.parentNode ? me.parentNode : document.body).insertBefore(f, me ? me.nextSibling : null);
})();
`
