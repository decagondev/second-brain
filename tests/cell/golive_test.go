package cell

import (
	"encoding/json"
	"strings"
	"testing"
)

// SB-9501 to SB-9507 through a running cell on the local company: the setup checklist and the
// go or no-go read the cell's own records; the sample space is the operators' and the pilot's
// alone, labelled Sample, apart from every company answer (LAW-50), and removed whole; the
// connector guide holds no secret; an announcement goes only on the confirmed count, once a
// person; activation is counts, never a person's id.
func TestSetUpInAnAfternoonThroughARunningCell(t *testing.T) {
	r, ids := startSeeded(t)
	told := &agentsTold{}
	r.cell.Send = told
	cp := []string{"Authorization", "Bearer " + cpToken}

	r.switchTo(t, ids["sam"])
	if code, _ := r.do(t, "GET", "/v1/admin/setup", ""); code != 403 {
		t.Fatalf("a member read the setup checklist: %d", code)
	}
	r.switchTo(t, ids["ann"])
	code, out := r.do(t, "GET", "/v1/admin/setup", "")
	var setup struct {
		Steps []struct{ ID, State, Evidence, Fix string }
		Done  int
		Live  bool
		Next  string
	}
	if code != 200 || json.Unmarshal([]byte(out), &setup) != nil || setup.Live {
		t.Fatalf("setup: %d %s", code, out)
	}
	state := map[string]string{}
	for _, s := range setup.Steps {
		state[s.ID] = s.State
		if s.State != "done" && s.Fix == "" {
			t.Fatalf("a step left with no fix: %+v", s)
		}
	}
	if state["connector:docs"] != "done" || state["pilot"] != "todo" || state["verify"] != "todo" || state["live"] != "todo" {
		t.Fatalf("setup steps: %v", state)
	}
	if code, _ := r.do(t, "GET", "/v1/cell/setup", ""); code != 401 {
		t.Fatalf("the control plane's setup without its identity: %d", code)
	}
	if code, cpOut := r.do(t, "GET", "/v1/cell/setup", "", cp...); code != 200 || !strings.Contains(cpOut, `"connector:docs"`) {
		t.Fatalf("the control plane's setup: %d %s", code, cpOut)
	}

	ready := func() (bool, map[string]bool) {
		t.Helper()
		code, out := r.do(t, "GET", "/v1/admin/ready", "")
		var v struct {
			Go       bool
			Blockers []struct{ ID, Fix string }
		}
		if code != 200 || json.Unmarshal([]byte(out), &v) != nil {
			t.Fatalf("ready: %d %s", code, out)
		}
		b := map[string]bool{}
		for _, x := range v.Blockers {
			b[x.ID] = true
		}
		return v.Go, b
	}
	if go_, b := ready(); go_ || !b["verify"] || !b["gate1"] || b["sample"] || b["fresh"] {
		t.Fatalf("a fresh pilot's go-live check: %v %v", go_, b)
	}
	if code, out := r.do(t, "POST", "/v1/cell/go-live", `{"reason":"too early"}`, cp...); code != 409 || !strings.Contains(out, "ENOTREADY") {
		t.Fatalf("going live on a no-go: %d %s", code, out)
	}

	// The sample space: not loaded, then loaded for operators and the pilot only.
	q := `{"question":"What are the depot hours?"}`
	if code, _ := r.do(t, "POST", "/v1/sample/ask", q); code != 503 {
		t.Fatalf("a sample ask with none loaded: %d", code)
	}
	if code, _ := r.do(t, "POST", "/v1/cell/sample", "", cp...); code != 200 {
		t.Fatal("add-sample")
	}
	code, out = r.do(t, "POST", "/v1/sample/ask", q)
	var ans struct {
		Trace  string
		Answer struct {
			Claims []struct {
				Cites []struct{ Cite, Title string }
			}
		}
	}
	if code != 200 || json.Unmarshal([]byte(out), &ans) != nil || len(ans.Answer.Claims) == 0 || len(ans.Answer.Claims[0].Cites) == 0 {
		t.Fatalf("a sample ask: %d %s", code, out)
	}
	for _, cl := range ans.Answer.Claims {
		for _, c := range cl.Cites {
			if !strings.HasPrefix(c.Cite, "sample:") || !strings.HasPrefix(c.Title, "Sample: ") {
				t.Fatalf("a sample answer cited %+v", c)
			}
		}
	}
	if code, _ := r.do(t, "GET", "/v1/traces/"+ans.Trace, ""); code == 200 {
		t.Fatal("a sample answer left a trace")
	}
	_, company := r.do(t, "POST", "/v1/ask", `{"question":"What are the depot hours?","fresh":true}`)
	if strings.Contains(company, `"sample:`) || strings.Contains(company, "Sample: ") {
		t.Fatalf("a company answer cited the sample (LAW-50): %s", company)
	}
	if _, b := ready(); !b["sample"] {
		t.Fatal("a cell with the sample loaded is ready")
	}
	r.switchTo(t, ids["sam"])
	if code, _ := r.do(t, "POST", "/v1/sample/ask", q); code != 403 {
		t.Fatalf("a member outside the pilot asked the sample: %d", code)
	}
	if code, _ := r.do(t, "DELETE", "/v1/cell/sample", "", cp...); code != 200 {
		t.Fatal("remove-sample")
	}
	r.switchTo(t, ids["ann"])
	if code, _ := r.do(t, "POST", "/v1/sample/ask", q); code != 503 {
		t.Fatalf("a removed sample answered: %d", code)
	}

	// The connector guide names fields, never values; a folder has no check before it syncs.
	code, out = r.do(t, "GET", "/v1/admin/connectors/guide", "")
	if code != 200 || !strings.Contains(out, `"vendor":"folder"`) {
		t.Fatalf("guide: %d %s", code, out)
	}
	if code, _ := r.do(t, "POST", "/v1/admin/connectors/docs/check", ""); code != 501 {
		t.Fatalf("a folder's check: %d", code)
	}

	// An announcement: previewed with the count, sent only on it, once a person.
	code, out = r.do(t, "GET", "/v1/admin/announcements/launch?group=support", "")
	var pre struct {
		Subject, Text string
		Count         int
	}
	if code != 200 || json.Unmarshal([]byte(out), &pre) != nil || pre.Count == 0 || !strings.Contains(pre.Text, "support") {
		t.Fatalf("preview: %d %s", code, out)
	}
	if code, _ := r.do(t, "POST", "/v1/admin/announcements/launch/send", `{"group":"support","confirm":999}`); code != 400 || len(told.got) != 0 {
		t.Fatalf("a send on the wrong count: %d %v", code, told.got)
	}
	body, _ := json.Marshal(map[string]any{"group": "support", "confirm": pre.Count})
	code, out = r.do(t, "POST", "/v1/admin/announcements/launch/send", string(body))
	if code != 200 || len(told.got) != pre.Count || !strings.HasPrefix(told.got[0], "announce ") {
		t.Fatalf("send: %d %s %v", code, out, told.got)
	}
	if _, out := r.do(t, "GET", "/v1/admin/announcements/launch?group=support", ""); !strings.Contains(out, `"count":0`) {
		t.Fatalf("a second preview still counts people who had it: %s", out)
	}
	if code, _ := r.do(t, "GET", "/v1/admin/announcements/party?group=support", ""); code != 400 {
		t.Fatal("an unknown announcement")
	}

	// Activation: counts only.
	code, out = r.do(t, "GET", "/v1/admin/activation", "")
	if code != 200 || !strings.Contains(out, `"spaces"`) {
		t.Fatalf("activation: %d %s", code, out)
	}
	for name, id := range ids {
		if strings.Contains(out, id) || strings.Contains(out, `"`+name+`"`) {
			t.Fatalf("activation named %s: %s", name, out)
		}
	}
	r.switchTo(t, ids["sam"])
	if code, _ := r.do(t, "GET", "/v1/spaces/operations/activation", ""); code != 403 {
		t.Fatalf("a member read a space's activation: %d", code)
	}
	r.switchTo(t, ids["ola"])
	if code, out := r.do(t, "GET", "/v1/spaces/operations/activation", ""); code != 200 {
		t.Fatalf("a steward's activation: %d %s", code, out)
	}
}
