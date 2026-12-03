package wire

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"example.com/second-brain/examples/local"
	"example.com/second-brain/internal/adapters/index/memory"
	"example.com/second-brain/internal/api"
	"example.com/second-brain/internal/core/activation"
	"example.com/second-brain/internal/core/announce"
	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/box"
	"example.com/second-brain/internal/core/connguide"
	"example.com/second-brain/internal/core/golive"
	"example.com/second-brain/internal/core/manifest"
	"example.com/second-brain/internal/core/notify"
	"example.com/second-brain/internal/core/onboard"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/retrieve"
	"example.com/second-brain/internal/core/sampledocs"
	"example.com/second-brain/internal/core/tenancy"
	"example.com/second-brain/internal/core/verify"
	"example.com/second-brain/internal/errs"
)

// Setting a company up in an afternoon (W94; sb-onboarding(7), Set up in an afternoon).

var goLiveMu sync.Mutex

func (c *Cell) setupPath(name string) string { return filepath.Join(c.Config.State, "setup", name) }

func readState(p string, v any) (bool, error) {
	b, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, json.Unmarshal(b, v)
}

func writeState(p string, v any) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(p, b)
}

// recordVerify keeps the last sb tenant verify's result for the setup checklist and the
// go-live check (SB-9501): when it ran, whether it passed and which laws failed.
func (c *Cell) recordVerify(rep verify.Report) {
	v := golive.Verified{At: time.Now().UTC(), Passed: rep.Passed()}
	for _, r := range rep.Results {
		if r.Status != "pass" {
			v.Failed = append(v.Failed, r.Law)
		}
	}
	if err := writeState(c.setupPath("verify.json"), v); err != nil && c.Log != nil {
		c.Log.Warn("verify_not_recorded", "error", "state")
	}
}

type liveRecord struct {
	At time.Time `json:"at"`
	By string    `json:"by"`
}

type sampleRecord struct {
	On bool      `json:"on"`
	At time.Time `json:"at"`
	By string    `json:"by"`
}

// SampleOn says the sample space is loaded: as sb space add-sample or remove-sample last
// left it, or sb-cell(5) sample before either ran.
func (c *Cell) SampleOn() bool {
	var r sampleRecord
	found, err := readState(c.setupPath("sample.json"), &r)
	if err != nil {
		return false
	}
	if !found {
		return c.Config.Sample
	}
	return r.On
}

// SetSample adds or removes the sample space, with one audit row before it takes effect.
func (c *Cell) SetSample(ctx context.Context, by string, on bool) error {
	state, reason := "added", "sample space added"
	if !on {
		state, reason = "removed", "sample space removed"
	}
	if _, err := c.Audit.Write(ctx, audit.Event{Actor: by, Kind: "config", Subject: "space:" + ask.SampleSpace, State: state, Reason: reason}); err != nil {
		return err
	}
	goLiveMu.Lock()
	defer goLiveMu.Unlock()
	return writeState(c.setupPath("sample.json"), sampleRecord{On: on, At: time.Now().UTC(), By: by})
}

// noTraces is the sample space's store: its answers leave no trace, conversation or saved
// answer behind, so removing the sample removes it whole.
type noTraces struct{ ask.Store }

func (noTraces) PutTrace(context.Context, ask.Trace) error { return nil }
func (noTraces) GetTrace(context.Context, string, string) (ask.Trace, bool, error) {
	return ask.Trace{}, false, nil
}
func (noTraces) AppendQuestion(context.Context, string, string, string, string) error { return nil }
func (noTraces) Questions(context.Context, string, string, string) ([]string, bool, error) {
	return nil, false, nil
}

// sampleAgent is the sample space's own agent over its own index (SB-9503): no company
// document can reach it and no sample document a company answer (LAW-50 proposed).
func (c *Cell) sampleAgent(base ask.Agent) (ask.Agent, error) {
	docs, err := sampledocs.Docs(local.Share, "share")
	if err != nil {
		return ask.Agent{}, err
	}
	tenant := c.Config.Tenant
	idx := memory.New().Bind(tenant)
	by := map[string][]ports.Chunk{}
	for _, ch := range sampledocs.Chunks(docs, tenant, c.Release) {
		by[ch.SourceID] = append(by[ch.SourceID], ch)
	}
	for id, cs := range by {
		if err := idx.Replace(context.Background(), tenant, ports.SourceRef{Kind: sampledocs.Kind, ID: id}, 1, cs); err != nil {
			return ask.Agent{}, err
		}
	}
	return ask.Agent{Tenant: tenant, Release: c.Release, Index: idx, Model: base.Model, Store: noTraces{base.Store},
		Auth:   retrieve.Authoriser{Connectors: map[string]ports.Connector{sampledocs.Kind: sampledocs.Connector{}}, Policy: c.Policy},
		Killed: base.Killed, NewID: base.NewID, Now: base.Now, Rate: base.Rate, AsksPerMinute: base.AsksPerMinute,
		Routes: base.Routes, Places: base.Places}, nil
}

func groupName(g string) string { return strings.TrimPrefix(g, "group:") }

// inPilot says user is in the manifest's pilot group.
func (c *Cell) inPilot(ctx context.Context, m manifest.Tenant, user string) bool {
	if m.PilotGroup == "" {
		return false
	}
	groups, err := c.Directory.GroupsOf(ctx, c.Config.Tenant, user)
	return err == nil && slices.Contains(groups, groupName(m.PilotGroup))
}

// GoLiveFacts are the cell's own records for the setup checklist and the go-live check.
func (c *Cell) GoLiveFacts(ctx context.Context) (golive.Facts, error) {
	now := time.Now()
	m := c.Manifest()
	f := golive.Facts{Now: now, PilotGroup: m.PilotGroup, Sample: c.SampleOn()}
	rep, err := c.Health(ctx, now)
	if err != nil {
		return f, err
	}
	ungated := c.ungated()
	f.Gated = !slices.Contains(ungated, ask.TierMain)
	for _, u := range ungated {
		if u != ask.TierMain {
			f.Ungated = append(f.Ungated, u)
		}
	}
	for kind := range m.Connectors {
		x := golive.Connector{Kind: kind, Configured: c.Parts().Connectors[kind] != nil}
		for _, h := range rep.Connectors {
			if h.Kind == kind {
				x.LastGood, x.FirstSync, x.Failure, x.Fix = h.LastSuccess, h.FirstSync != nil, h.Failure, h.Fix
			}
		}
		f.Connectors = append(f.Connectors, x)
	}
	if rep.Box != nil {
		f.Box = true
		if b, err := os.ReadFile(filepath.Join(c.Config.State, "host", "facts.json")); err == nil {
			if bf, err := box.Parse(b); err == nil {
				f.LastDrill, f.DrillOK = bf.LastDrill, bf.DrillOK
			}
		}
	}
	if m.PilotGroup != "" {
		if ids, err := c.Directory.Members(ctx, c.Config.Tenant, groupName(m.PilotGroup)); err == nil {
			f.PilotMembers = len(ids)
		}
	}
	ts, err := c.Traces.Between(ctx, c.Config.Tenant, now.Add(-14*24*time.Hour), now)
	if err != nil {
		return f, err
	}
	for _, t := range ts {
		if ask.Counted(t) {
			f.Asked++
		}
	}
	fb, err := c.Traces.FeedbackBetween(ctx, c.Config.Tenant, now.Add(-14*24*time.Hour), now)
	if err != nil {
		return f, err
	}
	for _, x := range fb {
		f.Feedback++
		if x.Rating == "up" {
			f.Up++
		}
	}
	var v golive.Verified
	if found, err := readState(c.setupPath("verify.json"), &v); err == nil && found {
		f.Verified = &v
	}
	var l liveRecord
	if found, err := readState(c.setupPath("live.json"), &l); err == nil && found {
		f.Live = &l.At
	}
	return f, nil
}

// Setup is the setup checklist now (SB-9501).
func (c *Cell) Setup(ctx context.Context) (golive.Checklist, error) {
	f, err := c.GoLiveFacts(ctx)
	if err != nil {
		return golive.Checklist{}, err
	}
	return golive.Setup(f), nil
}

// GoLiveReady is the go or no-go now (SB-9507).
func (c *Cell) GoLiveReady(ctx context.Context) (golive.Verdict, error) {
	f, err := c.GoLiveFacts(ctx)
	if err != nil {
		return golive.Verdict{}, err
	}
	return golive.Ready(f), nil
}

// ErrNotReady is a go-live refused on no-go.
var ErrNotReady = errors.New("wire: the cell isn't ready to go live")

// GoLive marks the cell live when it is ready, with one audit row; it ends the setup
// checklist. Going live again is a no-op.
func (c *Cell) GoLive(ctx context.Context, by, reason string) (golive.Verdict, error) {
	v, err := c.GoLiveReady(ctx)
	if err != nil {
		return v, err
	}
	if !v.Go {
		return v, ErrNotReady
	}
	var l liveRecord
	if found, err := readState(c.setupPath("live.json"), &l); err == nil && found {
		return v, nil
	}
	if _, err := c.Audit.Write(ctx, audit.Event{Actor: by, Kind: "config", Subject: "cell:" + c.Config.Tenant, State: "live", Reason: reason}); err != nil {
		return v, err
	}
	goLiveMu.Lock()
	defer goLiveMu.Unlock()
	return v, writeState(c.setupPath("live.json"), liveRecord{At: time.Now().UTC(), By: by})
}

// goLiveCP is the control plane's GET /v1/cell/setup, GET /v1/cell/ready, POST
// /v1/cell/go-live and POST|DELETE /v1/cell/sample, for sb tenant setup|ready|live and sb
// space add-sample|remove-sample.
func (c *Cell) goLiveCP(w http.ResponseWriter, r *http.Request) {
	if !c.guardControlPlane(w, r) {
		return
	}
	w.Header().Set("Content-Type", "application/json")
	switch r.URL.Path {
	case "/v1/cell/setup":
		got, err := c.Setup(r.Context())
		if err != nil {
			refuseJSON(w, errs.EUNAVAIL, "The setup checklist can't be read right now.")
			return
		}
		_ = json.NewEncoder(w).Encode(got)
	case "/v1/cell/ready":
		got, err := c.GoLiveReady(r.Context())
		if err != nil {
			refuseJSON(w, errs.EUNAVAIL, "The go-live check can't be read right now.")
			return
		}
		_ = json.NewEncoder(w).Encode(got)
	case "/v1/cell/go-live":
		var body struct {
			Reason string `json:"reason"`
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body) != nil || strings.TrimSpace(body.Reason) == "" {
			refuseJSON(w, errs.EINVAL, `The body must be JSON such as {"reason": "Gate 1 passed"}.`)
			return
		}
		v, err := c.GoLive(r.Context(), "sys_control_plane", body.Reason)
		switch {
		case errors.Is(err, ErrNotReady):
			ids := make([]string, 0, len(v.Blockers))
			for _, b := range v.Blockers {
				ids = append(ids, b.ID)
			}
			refuseJSON(w, errs.ENOTREADY, "Not ready to go live: "+strings.Join(ids, ", ")+". sb tenant ready shows each fix.")
		case err != nil:
			refuseJSON(w, errs.EUNAVAIL, "The cell couldn't be marked live; nothing changed.")
		default:
			_ = json.NewEncoder(w).Encode(map[string]any{"live": true, "ready": v})
		}
	case "/v1/cell/sample":
		on := r.Method == http.MethodPost
		if err := c.SetSample(r.Context(), "sys_control_plane", on); err != nil {
			refuseJSON(w, errs.EUNAVAIL, "The sample space couldn't be changed; nothing changed.")
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"sample": on})
	default:
		refuseJSON(w, errs.EINVAL, "No such setup endpoint.")
	}
}

type sentRecord map[string][]string

// announcements are the preview and the send of an announcement (SB-9505).
func (c *Cell) announcement(ctx context.Context, m manifest.Tenant, name, group string) (api.Announcement, []string, error) {
	if group == "" {
		return api.Announcement{}, nil, fmt.Errorf("%w: none named", api.ErrNoGroup)
	}
	members, err := c.Directory.Members(ctx, c.Config.Tenant, groupName(group))
	if err != nil {
		return api.Announcement{}, nil, fmt.Errorf("%w: %s", api.ErrNoGroup, groupName(group))
	}
	var sent sentRecord
	if _, err := readState(c.setupPath("announced.json"), &sent); err != nil {
		return api.Announcement{}, nil, err
	}
	pending := announce.Pending(name, members, sent)
	d := announce.Data{Company: m.Tenant, URL: c.Config.BaseURL}
	for spName, sp := range m.Spaces {
		if ask.Apart(spName) || !slices.ContainsFunc(sp.Members, func(g string) bool { return groupName(g) == groupName(group) || groupName(g) == "everyone" }) {
			continue
		}
		d.Spaces = append(d.Spaces, spName)
		d.Starters = append(d.Starters, manifest.Templates[sp.Template].Starters...)
	}
	msg, err := announce.Render(name, d)
	if err != nil {
		return api.Announcement{}, nil, err
	}
	return api.Announcement{Message: msg, Group: groupName(group), Count: len(pending)}, pending, nil
}

// SendAnnouncement sends announcement name to group's members who haven't had it, only when
// confirm is that count, recording each person as they're sent to and auditing the count.
func (c *Cell) SendAnnouncement(ctx context.Context, by, name, group string, confirm int) (int, error) {
	m := c.Manifest()
	a, pending, err := c.announcement(ctx, m, name, group)
	if err != nil {
		return 0, err
	}
	if err := announce.Confirm(pending, confirm); err != nil {
		return 0, err
	}
	send := c.Send
	if send == nil {
		send = c.Notifier()
	}
	if send == nil {
		return 0, errors.New("wire: the cell has nothing to send announcements through")
	}
	if _, err := c.Audit.Write(ctx, audit.Event{Actor: by, Kind: "config", Subject: "announcement:" + name,
		State: "sent", Reason: fmt.Sprintf("%s to %d people in %s", name, len(pending), a.Group)}); err != nil {
		return 0, err
	}
	goLiveMu.Lock()
	defer goLiveMu.Unlock()
	var sent sentRecord
	if _, err := readState(c.setupPath("announced.json"), &sent); err != nil {
		return 0, err
	}
	if sent == nil {
		sent = sentRecord{}
	}
	n := 0
	for _, id := range pending {
		u, found, err := c.Directory.User(ctx, c.Config.Tenant, id)
		if err != nil || !found || !u.Active || len(u.Emails) == 0 {
			continue
		}
		err = send.Send(ctx, notify.Person{ID: u.ID, Email: u.Emails[0]}, notify.Message{Kind: notify.KindAnnounce,
			Text: a.Subject + "\n\n" + a.Text, Link: strings.TrimSuffix(c.Config.BaseURL, "/") + "/"})
		if err != nil && !errors.Is(err, notify.ErrNoSuchPerson) {
			break
		}
		sent[name] = append(sent[name], id)
		n++
	}
	return n, writeState(c.setupPath("announced.json"), sent)
}

// activationPeople is what each member of the given ids did in the window (SB-9506).
func (c *Cell) activationPeople(ctx context.Context, ids map[string]bool) (map[string]activation.Person, error) {
	now := time.Now()
	from := now.Add(-activation.Window)
	ts, err := c.Traces.Between(ctx, c.Config.Tenant, now.Add(-90*24*time.Hour), now)
	if err != nil {
		return nil, err
	}
	asks := map[string][]ask.Trace{}
	for _, t := range ts {
		if ids[t.User] && ask.Counted(t) {
			asks[t.User] = append(asks[t.User], t)
		}
	}
	out := map[string]activation.Person{}
	for id := range ids {
		var p activation.Person
		var times []time.Time
		var mine []ask.Trace
		first := now
		for _, t := range asks[id] {
			if t.At.Before(first) {
				first = t.At
			}
			if !t.At.Before(from) {
				times = append(times, t.At)
				mine = append(mine, t)
			}
		}
		p.Asked, p.CameBack = len(times) > 0, activation.CameBack(times)
		if !first.Before(from) {
			for _, n := range ask.FoundNothingBySpace(mine, from, now.Add(time.Second)) {
				p.NewFoundNothing += n
			}
		}
		if ss, err := c.Sessions.ListUser(ctx, c.Config.Tenant, id); err == nil {
			for _, s := range ss {
				p.SignedIn = p.SignedIn || !s.Validated.Before(from) || !s.SignedIn.Before(from)
			}
		}
		if saved, err := c.Traces.SavedOf(ctx, c.Config.Tenant, id); err == nil {
			p.Saved = len(saved) > 0
		}
		if prefs, err := c.Traces.NotifyPrefs(ctx, c.Config.Tenant, id); err == nil {
			st := prefs.Onboard
			p.OpenedCite = st.Has(onboard.StepCheck) || st.Has(onboard.MarkSource)
			p.FinishedGuide = st.Has(onboard.StepAsk) && st.Has(onboard.StepCheck) && st.Has(onboard.StepKeep)
		}
		out[id] = p
	}
	return out, nil
}

// spaceMembers are each space's member ids, help and sample apart.
func (c *Cell) spaceMembers(ctx context.Context, m manifest.Tenant, only string) (map[string][]string, map[string]bool) {
	spaces, all := map[string][]string{}, map[string]bool{}
	for name, sp := range m.Spaces {
		if ask.Apart(name) || (only != "" && name != only) {
			continue
		}
		for _, g := range sp.Members {
			ids, err := c.Directory.Members(ctx, c.Config.Tenant, groupName(g))
			if err != nil {
				continue
			}
			spaces[name] = append(spaces[name], ids...)
			for _, id := range ids {
				all[id] = true
			}
		}
	}
	return spaces, all
}

// Activation are every space's activation counts (SB-9506).
func (c *Cell) Activation(ctx context.Context) ([]activation.Row, error) {
	spaces, all := c.spaceMembers(ctx, c.Manifest(), "")
	people, err := c.activationPeople(ctx, all)
	if err != nil {
		return nil, err
	}
	return activation.Of(spaces, people), nil
}

// goLive wires the setup checklist, the go-live check, guided connectors, announcements,
// activation and the sample space (SB-9501 to SB-9507).
func (c *Cell) goLive(m manifest.Tenant, agent ask.Agent, stewards ask.Stewards) api.GoLive {
	h := api.GoLive{Policy: c.Policy, Tenant: c.Config.Tenant, Setup: c.Setup, Ready: c.GoLiveReady, Activation: c.Activation,
		Guides: func() []connguide.Guide { return connguide.Of(m.Connectors, c.Config.Tenant) },
		Check: func(ctx context.Context, kind string) (any, error) {
			conn := c.Parts().Connectors[kind]
			if conn == nil {
				return nil, api.ErrNoCheck
			}
			checks, err := CheckConnector(ctx, conn, m)
			if errors.Is(err, ErrConfig) {
				return nil, api.ErrNoCheck
			}
			return checks, err
		},
		Preview: func(ctx context.Context, name, group string) (api.Announcement, error) {
			a, _, err := c.announcement(ctx, m, name, group)
			return a, err
		},
		Send: func(ctx context.Context, s tenancy.Scope, name, group string, confirm int) (int, error) {
			return c.SendAnnouncement(ctx, s.User(), name, group, confirm)
		},
		SpaceActivation: func(ctx context.Context, s tenancy.Scope, space string) (activation.Row, bool, error) {
			if ask.Apart(space) || !stewards.IsSteward(ctx, s, space) {
				return activation.Row{}, false, ask.ErrNotSteward
			}
			spaces, all := c.spaceMembers(ctx, m, space)
			people, err := c.activationPeople(ctx, all)
			if err != nil {
				return activation.Row{}, false, err
			}
			row, ok := activation.Space(space, spaces[space], people)
			return row, ok, nil
		},
	}
	sample, err := c.sampleAgent(agent)
	h.SampleAsk = func(ctx context.Context, s tenancy.Scope, req ask.Request) (ask.Response, error) {
		if err != nil || !c.SampleOn() {
			return ask.Response{}, api.ErrNoSample
		}
		if !c.isOperator(ctx, s) && !c.inPilot(ctx, m, s.User()) {
			return ask.Response{}, api.ErrNotSample
		}
		return sample.Ask(ctx, s, req)
	}
	return h
}
