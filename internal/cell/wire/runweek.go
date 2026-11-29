package wire

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/manifest"
	"example.com/second-brain/internal/core/notify"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/tenancy"
)

// Run the week (SB-6601 to SB-6607): metric values kept under state/metrics, one file a
// space, numbers and document ids only; and the business tick the notify job runs, which
// computes each metric once a week as its owner, proposes issues, tells goal owners, drafts
// each meeting's agenda and reads its transcript back.

var spaceKeyFile = regexp.MustCompile(`^spc_[a-z0-9][a-z0-9-]{0,62}$`)

// metricFiles keeps metric snapshots as JSON files under state/metrics.
type metricFiles struct{ dir string }

func (m metricFiles) path(space string) (string, bool) {
	if !spaceKeyFile.MatchString(space) {
		return "", false
	}
	return filepath.Join(m.dir, space+".json"), true
}

func (m metricFiles) MetricSnapshots(_ context.Context, _, space string) (map[string]ask.MetricSnapshot, error) {
	out := map[string]ask.MetricSnapshot{}
	p, ok := m.path(space)
	if !ok {
		return out, nil
	}
	b, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	return out, json.Unmarshal(b, &out)
}

func (m metricFiles) PutMetricSnapshots(_ context.Context, _, space string, snaps map[string]ask.MetricSnapshot) error {
	p, ok := m.path(space)
	if !ok {
		return errors.New("wire: not a space")
	}
	return writeJSONFile(p, snaps)
}

func (c *Cell) scores() metricFiles { return metricFiles{filepath.Join(c.Config.State, "metrics")} }

// businessState is state/business/state.json: when each space's metrics were last
// computed, each space's latest agenda and the transcripts already read back.
type businessState struct {
	Computed    map[string]string    `json:"computed"` // space -> ISO week
	Agendas     map[string]agendaRec `json:"agendas"`
	Transcripts map[string]bool      `json:"transcripts"`
	// Roles are each role's active holders by email, space/role (SB-6705).
	Roles map[string][]string `json:"roles"`
	// Contracts are the contract versions (cites) already read (SB-6801), and Reviews each
	// space's last business review's month (SB-6805).
	Contracts map[string]bool   `json:"contracts"`
	Reviews   map[string]string `json:"reviews"`
	// Yearly is the year each space's yearly plan was last drafted for (SB-6907), and Health
	// the quarter each space's health check was last opened (SB-7007).
	Yearly map[string]int    `json:"yearly"`
	Health map[string]string `json:"health"`
}

type agendaRec struct {
	Week    string    `json:"week"`
	ID      string    `json:"id"`
	At      time.Time `json:"at"`
	Meeting string    `json:"meeting"` // YYYY-MM-DD
}

func (c *Cell) businessPath() string { return filepath.Join(c.Config.State, "business", "state.json") }

func (c *Cell) readBusiness() (businessState, error) {
	st := businessState{Computed: map[string]string{}, Agendas: map[string]agendaRec{}, Transcripts: map[string]bool{}, Roles: map[string][]string{},
		Contracts: map[string]bool{}, Reviews: map[string]string{}, Yearly: map[string]int{}, Health: map[string]string{}}
	b, err := os.ReadFile(c.businessPath())
	if errors.Is(err, fs.ErrNotExist) {
		return st, nil
	}
	if err != nil {
		return st, err
	}
	if err := json.Unmarshal(b, &st); err != nil {
		return st, err
	}
	if st.Computed == nil {
		st.Computed = map[string]string{}
	}
	if st.Agendas == nil {
		st.Agendas = map[string]agendaRec{}
	}
	if st.Transcripts == nil {
		st.Transcripts = map[string]bool{}
	}
	if st.Roles == nil {
		st.Roles = map[string][]string{}
	}
	if st.Contracts == nil {
		st.Contracts = map[string]bool{}
	}
	if st.Reviews == nil {
		st.Reviews = map[string]string{}
	}
	if st.Yearly == nil {
		st.Yearly = map[string]int{}
	}
	if st.Health == nil {
		st.Health = map[string]string{}
	}
	return st, nil
}

// RunBusiness is the business tick at now: what to tell, each once by its key.
func (c *Cell) RunBusiness(ctx context.Context, now time.Time) ([]notify.AgentAlert, error) {
	st, err := c.readBusiness()
	if err != nil {
		return nil, err
	}
	m := c.Manifest()
	var out []notify.AgentAlert
	for _, name := range sortedSpaces(m) {
		more, err := c.runWeek(ctx, m, name, now, &st)
		if err != nil {
			return nil, err
		}
		out = append(out, more...)
		if more, err = c.whoDoes(ctx, m, name, now, &st); err != nil { // SB-6701 to SB-6707
			return nil, err
		}
		out = append(out, more...)
		if more, err = c.datesRisks(ctx, m, name, now, &st); err != nil { // SB-6801 to SB-6805
			return nil, err
		}
		out = append(out, more...)
		if err = c.strategy(ctx, m, name, now, &st); err != nil { // SB-6903 to SB-6907
			return nil, err
		}
		if more, err = c.decide(ctx, m, name, now, &st); err != nil { // SB-7002 to SB-7007
			return nil, err
		}
		out = append(out, more...)
		if more, err = c.prove(ctx, m, name, now); err != nil { // SB-7102
			return nil, err
		}
		out = append(out, more...)
	}
	if _, err := c.Parts().Stewards.ProposeWaitIssues(ctx); err != nil { // SB-6902
		return nil, err
	}
	more, err := c.book(ctx, now) // SB-7203 to SB-7207
	if err != nil {
		return nil, err
	}
	out = append(out, more...)
	return out, writeJSONFile(c.businessPath(), st)
}

// runWeek is one space's part of the tick.
func (c *Cell) runWeek(ctx context.Context, m manifest.Tenant, name string, now time.Time, st *businessState) ([]notify.AgentAlert, error) {
	key := ask.SpaceKey(name)
	x := c.Parts().Stewards
	week := ask.PeriodOf(now, "weekly")
	if st.Computed[name] != week {
		if err := c.computeMetrics(ctx, name, now); err != nil {
			return nil, err
		}
		st.Computed[name] = week
	}
	var out []notify.AgentAlert
	// Issues proposed by metrics red two periods running (SB-6605).
	snaps, err := c.scores().MetricSnapshots(ctx, c.Config.Tenant, key)
	if err != nil {
		return nil, err
	}
	metrics, err := c.metricDocs(ctx, key)
	if err != nil {
		return nil, err
	}
	for _, ch := range metrics {
		meta, problems, _ := ask.ParseMetric(ch.Text)
		snap := snaps[ch.Kind+":"+ch.SourceID]
		n := len(snap.Points)
		if len(problems) == 0 && snap.Doc == ch.Kind+":"+ch.SourceID { // early warnings for the owner (SB-6906)
			for _, w := range ask.WarningsOf(meta, name, snap, now) {
				owner, err := c.ownerEmail(ctx, name, meta.Owner)
				if err != nil {
					return nil, err
				}
				if ids, err := c.activeByEmail(ctx, owner); err == nil && len(ids) == 1 {
					out = append(out, notify.AgentAlert{Kind: notify.KindGoal, Key: "metric-" + hashKey(ch.Kind+":"+ch.SourceID) + "-" + w.Key, To: ids,
						Text: w.Text, Space: name})
				}
			}
		}
		if len(problems) > 0 || n < 2 || meta.Green(snap.Points[n-1].Value) || meta.Green(snap.Points[n-2].Value) {
			continue
		}
		if _, err := x.ProposeIssue(ctx, name, "metric:"+ch.Kind+":"+ch.SourceID, "Off target two periods running: "+titleOf(ch)); err != nil {
			return nil, err
		}
	}
	user, err := c.firstSteward(ctx, m, key)
	if err != nil || user == "" {
		return out, err
	}
	s, err := c.ScopeAs(ctx, user, key)
	if err != nil {
		return out, nil //nolint:nilerr // the steward is gone by now: nothing to run as
	}
	// Goals whose key results are red two periods running (SB-6604, SB-6605).
	risky, err := x.GoalsAtRisk(ctx, s, name)
	if errors.Is(err, ask.ErrNotMember) { // BUG-0034: a steward who isn't a member sees no goals; the tick goes on
		risky, err = nil, nil
	}
	if err != nil {
		return nil, err
	}
	for _, g := range risky {
		if _, err := x.ProposeIssue(ctx, name, "goal:"+g.Key(), "Goal at risk: "+g.Title); err != nil {
			return nil, err
		}
		if ids, err := c.activeByEmail(ctx, g.Owner); err == nil && len(ids) == 1 {
			out = append(out, notify.AgentAlert{Kind: notify.KindGoal, Key: "goal-" + hashKey(g.Key()) + "-" + week, To: ids,
				Text: "One of your goals in " + name + " is at risk: its key results have been off target two periods running.", Space: name})
		}
	}
	// The weekly meeting (SB-6606, SB-6607).
	if day := m.Spaces[name].Meeting; day != "" {
		if err := c.meeting(ctx, s, name, day, now, st); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// computeMetrics computes each metric of space name as its owner, the one active user with
// its owner's email; a metric with no such owner keeps its old values.
func (c *Cell) computeMetrics(ctx context.Context, name string, now time.Time) error {
	key := ask.SpaceKey(name)
	metrics, err := c.metricDocs(ctx, key)
	if err != nil {
		return err
	}
	if len(metrics) == 0 {
		return nil
	}
	store := c.scores()
	was, err := store.MetricSnapshots(ctx, c.Config.Tenant, key)
	if err != nil {
		return err
	}
	next := map[string]ask.MetricSnapshot{}
	x := c.Parts().Stewards
	// Formula metrics last, from the values this run kept for the metrics they name
	// (SB-6905).
	sort.SliceStable(metrics, func(i, j int) bool {
		mi, _, _ := ask.ParseMetric(metrics[i].Text)
		mj, _, _ := ask.ParseMetric(metrics[j].Text)
		return mi.Source != "formula" && mj.Source == "formula"
	})
	kept := false
	for _, ch := range metrics {
		k := ch.Kind + ":" + ch.SourceID
		meta, problems, _ := ask.ParseMetric(ch.Text)
		if len(problems) > 0 {
			continue
		}
		if meta.Source == "formula" && !kept {
			for k2, v := range was {
				if _, ok := next[k2]; !ok {
					next[k2] = v
				}
			}
			if err := store.PutMetricSnapshots(ctx, c.Config.Tenant, key, next); err != nil {
				return err
			}
			kept = true
		}
		next[k] = was[k]
		owner, err := c.ownerEmail(ctx, name, meta.Owner) // SB-6702: a role's first active holder
		if err != nil {
			return err
		}
		ids, err := c.activeByEmail(ctx, owner)
		if err != nil {
			return err
		}
		if len(ids) != 1 {
			continue
		}
		s, err := c.ScopeAs(ctx, ids[0], key)
		if err != nil {
			continue
		}
		snap, err := x.ComputeMetric(ctx, s, ch, name, was[k], now)
		if err != nil {
			return err
		}
		next[k] = snap
	}
	return store.PutMetricSnapshots(ctx, c.Config.Tenant, key, next)
}

// metricDocs are the latest first chunks of the metrics a space holds, unchecked: only
// their front matter is read, and nothing of them is shown.
func (c *Cell) metricDocs(ctx context.Context, key string) ([]ports.Chunk, error) {
	return c.recordDocs(ctx, key, ask.RecordMetric)
}

func (c *Cell) recordDocs(ctx context.Context, key, typ string) ([]ports.Chunk, error) {
	lk, ok := c.Index.(ports.DocLookup)
	if !ok {
		return nil, nil
	}
	chunks, err := lk.Docs(ctx, c.Config.Tenant, ports.DocQuery{Space: key})
	if err != nil {
		return nil, err
	}
	var out []ports.Chunk
	for _, ch := range latest(chunks) {
		if ch.Start == 0 && strings.EqualFold(frontType(ch.Text), typ) {
			out = append(out, ch)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

var typeLine = regexp.MustCompile(`(?m)^type:\s*["']?([a-z-]+)`)

// frontType is the type a document's front matter names, if any.
func frontType(text string) string {
	i := strings.Index(text, "---\n")
	if i < 0 || i > 400 {
		return ""
	}
	head := text[i+4:]
	if j := strings.Index(head, "\n---"); j >= 0 {
		head = head[:j]
	} else {
		return ""
	}
	if mm := typeLine.FindStringSubmatch(head); mm != nil {
		return mm[1]
	}
	return ""
}

// hashKey is a short hash of a document key, for a notice's once-key: no id in the file.
func hashKey(k string) string {
	sum := sha256.Sum256([]byte(k))
	return hex.EncodeToString(sum[:8])
}

func titleOf(ch ports.Chunk) string {
	if ch.Title != "" {
		return ch.Title
	}
	return ch.SourceID
}

// meetingDay is the date of the next meeting on weekday day, in zone, on or after now's
// next working day, and the working day before it, when its agenda is drafted.
func meetingDay(now time.Time, day string, zone *time.Location) (meeting, draft time.Time) {
	want := map[string]time.Weekday{"monday": time.Monday, "tuesday": time.Tuesday, "wednesday": time.Wednesday, "thursday": time.Thursday, "friday": time.Friday}[day]
	t := now.In(zone)
	d := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, zone)
	for i := 1; i <= 7; i++ {
		if m := d.AddDate(0, 0, i); m.Weekday() == want {
			meeting = m
			break
		}
	}
	draft = meeting.AddDate(0, 0, -1)
	for draft.Weekday() == time.Saturday || draft.Weekday() == time.Sunday {
		draft = draft.AddDate(0, 0, -1)
	}
	return meeting, draft
}

// meeting drafts the next agenda on its day, after 08:00, once a week, and reads back
// the transcripts of the last meeting (SB-6606, SB-6607).
func (c *Cell) meeting(ctx context.Context, s tenancy.Scope, name, day string, now time.Time, st *businessState) error {
	zone := workZone(c.Manifest())
	x := c.Parts().Stewards
	meet, draft := meetingDay(now, day, zone)
	local := now.In(zone)
	last := st.Agendas[name]
	if sameDay(local, draft) && local.Hour() >= 8 && last.Meeting != meet.Format(time.DateOnly) {
		since := last.At
		if since.IsZero() {
			since = now.AddDate(0, 0, -7)
		}
		sq, err := x.DraftAgenda(ctx, s, name, since, meet)
		if err != nil {
			return err
		}
		st.Agendas[name] = agendaRec{Week: ask.PeriodOf(meet, "weekly"), ID: sq.ID, At: now.UTC(), Meeting: meet.Format(time.DateOnly)}
		last = st.Agendas[name]
	}
	if last.Meeting == "" {
		return nil
	}
	held, err := time.ParseInLocation(time.DateOnly, last.Meeting, zone)
	if err != nil || now.Before(held) {
		return nil //nolint:nilerr // the meeting hasn't happened yet: nothing to read back
	}
	lk, ok := c.Index.(ports.DocLookup)
	if !ok {
		return nil
	}
	// The meeting's transcripts: first seen in the week before it up to two days after.
	chunks, err := lk.Docs(ctx, c.Config.Tenant, ports.DocQuery{Space: ask.SpaceKey(name), SeenSince: held.AddDate(0, 0, -7)})
	if err != nil {
		return err
	}
	for _, ch := range latest(chunks) {
		k := ch.Kind + ":" + ch.SourceID
		if ch.Start != 0 || st.Transcripts[k] || ch.Seen.Before(held.AddDate(0, 0, -7)) || ch.Seen.After(held.AddDate(0, 0, 2)) || !isTranscriptDoc(ch) {
			continue
		}
		st.Transcripts[k] = true
		text, err := x.Transcript(ctx, s, ch)
		if err != nil {
			return err
		}
		if text == "" {
			continue
		}
		if _, err := x.ProposeSolved(ctx, s, name, k, text); err != nil {
			return err
		}
	}
	return nil
}

func sameDay(a, b time.Time) bool {
	return a.Year() == b.Year() && a.Month() == b.Month() && a.Day() == b.Day()
}

// isTranscriptDoc is a meeting's transcript or notes, as the brain types documents.
func isTranscriptDoc(ch ports.Chunk) bool {
	t := ask.TypeOf(ch)
	return t == "transcript" || strings.EqualFold(frontType(ch.Text), "transcript") || strings.Contains(strings.ToLower(ch.SourceID), "transcript") ||
		strings.Contains(strings.ToLower(ch.Title), "meeting notes")
}
