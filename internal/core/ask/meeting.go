package ask

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/manifest"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/retrieve"
	"example.com/second-brain/internal/core/tenancy"
)

// The weekly team meeting (sb-departments(7), The weekly team meeting; SB-6606, SB-6607): a
// space that names its meeting day gets, the working day before, an agenda drafted by code
// from what its steward can open now: metrics off target, goals at risk, the week's
// headlines, the top issues and the action items due. No model writes it. The steward
// edits and publishes it under notes/NAME/meetings/. A transcript of the meeting then
// proposes which issues it solved, for the steward to confirm, and the next agenda starts
// with what is still open.

// DraftMeeting is a meeting agenda's draft kind, and AgentMeeting the name it is marked
// with: code, not a model, drafted it.
const (
	DraftMeeting = "meeting"
	AgentMeeting = "team-meeting"
)

// The agenda's sections, in order.
const (
	AgendaOpen      = "Still open from last week"
	AgendaOffTarget = "Metrics off target"
	AgendaAtRisk    = "Goals at risk"
	AgendaHeadlines = "Headlines"
	AgendaIssues    = "Issues"
	AgendaActions   = "Action items due"
)

// MaxAgendaLines is the most lines in one agenda section.
const MaxAgendaLines = 7

// DraftAgenda drafts space name's next meeting agenda as s (one of its stewards) and puts it
// in the space's queue: headlines since since, action items due by due.
func (x Stewards) DraftAgenda(ctx context.Context, s tenancy.Scope, name string, since, due time.Time) (StewardQuestion, error) {
	if _, _, err := x.steward(ctx, s, name); err != nil {
		return StewardQuestion{}, err
	}
	var b agendaBuilder
	// Still open: issues a transcript said were solved that no steward has confirmed.
	iss, err := x.Issues(ctx, s, name)
	if err != nil {
		return StewardQuestion{}, err
	}
	for _, i := range iss.Open {
		if i.Proposed != nil {
			b.line(AgendaOpen, "- Solved in the meeting? Confirm or reopen: "+i.Text, "")
		}
	}
	sc, err := x.Scorecard(ctx, s, name)
	if err != nil {
		return StewardQuestion{}, err
	}
	for _, r := range sc.Metrics {
		if r.Green != nil && !*r.Green {
			b.line(AgendaOffTarget, fmt.Sprintf("- %s: %s %s against a target of %s", r.Title, formatNumber(*r.Latest), r.Unit, formatNumber(r.Target)), r.Title)
			b.source(r.key)
		}
	}
	b.counted(AgendaOffTarget, sc.Hidden, "metric")
	gs, err := x.Goals(ctx, s, name)
	if err != nil {
		return StewardQuestion{}, err
	}
	for _, g := range flatGoals(gs.Quarters) {
		if g.Status == "at risk" || g.Status == "off track" || g.AtRisk {
			st := g.Status
			if st == "" || st == "on track" {
				st = "key results off target"
			}
			b.line(AgendaAtRisk, fmt.Sprintf("- %s (%s)", g.Title, st), g.Title)
			b.source(g.key)
		}
	}
	heads, hidden, err := x.headlines(ctx, s, name, since)
	if err != nil {
		return StewardQuestion{}, err
	}
	for _, h := range heads {
		b.line(AgendaHeadlines, "- "+h.Title, h.Title)
		b.source(h.Kind + ":" + h.SourceID)
	}
	b.counted(AgendaHeadlines, hidden, "headline")
	n := 0
	for _, i := range iss.Open {
		if i.Proposed == nil {
			n++
			b.line(AgendaIssues, fmt.Sprintf("%d. %s", n, i.Text), "")
		}
	}
	if x.Actions != nil {
		as, err := x.Actions.ActionsIn(ctx, x.Agent.Tenant, name)
		if err != nil {
			return StewardQuestion{}, fmt.Errorf("%w: actions: %v", ErrUnavailable, err)
		}
		sort.SliceStable(as, func(i, j int) bool { return as[i].Due < as[j].Due })
		closed := 0
		for _, a := range as {
			if a.DoneAt != nil || a.Due == "" || a.Due > due.Format(time.DateOnly) {
				continue
			}
			if open, err := x.Agent.openAll(ctx, s, []string{a.Doc}); err != nil {
				return StewardQuestion{}, err
			} else if !open {
				closed++
				continue
			}
			b.line(AgendaActions, fmt.Sprintf("- %s (%s, due %s)", a.Text, a.Owner, a.Due), "")
		}
		b.counted(AgendaActions, closed, "action item")
	}
	var order []manifest.AgendaSection
	if x.AgendaSkill != nil {
		if in := x.AgendaSkill(name); in != "" {
			order, _ = manifest.AgendaOrder(in) // checked when the manifest was applied
		}
	}
	text := b.textIn(order)
	if text == "" {
		text = "Nothing is off target, at risk, new, open or due this week."
	}
	title := "Agenda: " + strings.TrimPrefix(name, "spc_") + " meeting, " + due.Format(time.DateOnly)
	sq := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: s.User(), Question: title, Space: SpaceKey(name), At: x.Now().UTC(),
		Thread: &SavedThread{Text: text, Agent: AgentMeeting, Kind: DraftMeeting, Release: x.Agent.Release, Asked: title, Sources: b.sources}}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: sq.ID, State: "drafted",
		PayloadSHA256: hashOf(text), Reason: "team-meeting drafted an agenda", Space: name}); err != nil {
		return StewardQuestion{}, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	if err := x.Store.PutStewardQuestion(ctx, sq); err != nil {
		return StewardQuestion{}, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	return sq, nil
}

// agendaBuilder collects an agenda's lines by section, each section at most MaxAgendaLines,
// and the documents it cites.
type agendaBuilder struct {
	lines   map[string][]string
	more    map[string]int
	sources []string
	names   map[string]string // a section's heading, when a skill renames it
}

func (b *agendaBuilder) line(section, text, cite string) {
	if b.lines == nil {
		b.lines, b.more = map[string][]string{}, map[string]int{}
	}
	if len(b.lines[section]) == MaxAgendaLines {
		b.more[section]++
		return
	}
	text = strings.Join(strings.Fields(text), " ")
	if cite != "" {
		text += " [" + cite + "]"
	}
	b.lines[section] = append(b.lines[section], text)
}

func (b *agendaBuilder) source(key string) {
	for _, s := range b.sources {
		if s == key {
			return
		}
	}
	b.sources = append(b.sources, key)
}

// counted adds a line counting what the steward can't open, never naming it.
func (b *agendaBuilder) counted(section string, n int, what string) {
	if n == 0 {
		return
	}
	if b.lines == nil {
		b.lines, b.more = map[string][]string{}, map[string]int{}
	}
	s := what
	if n != 1 {
		s += "s"
	}
	b.lines[section] = append(b.lines[section], fmt.Sprintf("- and %d %s you can't open", n, s))
}

func (b *agendaBuilder) text() string {
	return b.textOf([]string{AgendaOpen, AgendaOffTarget, AgendaAtRisk, AgendaHeadlines, AgendaIssues, AgendaActions})
}

// textIn is the agenda in the order and with the names of the space's team-meeting skill
// (SB-6902): every section, renamed or not, none dropped.
func (b *agendaBuilder) textIn(order []manifest.AgendaSection) string {
	if len(order) == 0 {
		return b.text()
	}
	secs := make([]string, 0, len(order))
	b.names = map[string]string{}
	for _, o := range order {
		secs = append(secs, o.Section)
		b.names[o.Section] = o.Name
	}
	return b.textOf(secs)
}

// textOf is the sections in order, each with its heading; an empty one is left out.
func (b *agendaBuilder) textOf(sections []string) string {
	var out []string
	for _, sec := range sections {
		ls := b.lines[sec]
		if len(ls) == 0 {
			continue
		}
		if m := b.more[sec]; m > 0 {
			ls = append(ls, fmt.Sprintf("- and %d more", m))
		}
		head := sec
		if n := b.names[sec]; n != "" {
			head = n
		}
		out = append(out, "## "+head+"\n"+strings.Join(ls, "\n"))
	}
	t := strings.Join(out, "\n\n")
	if rs := []rune(t); len(rs) > MaxReply {
		t = string(rs[:MaxReply-1]) + "…"
	}
	return t
}

// headlines are the decisions and published updates space name's documents first showed
// since since, that s may open now, newest first, and how many they can't.
func (x Stewards) headlines(ctx context.Context, s tenancy.Scope, name string, since time.Time) ([]ports.Chunk, int, error) {
	lk, ok := x.Agent.Index.(ports.DocLookup)
	if !ok {
		return nil, 0, nil
	}
	chunks, err := lk.Docs(ctx, x.Agent.Tenant, ports.DocQuery{Space: SpaceKey(name)})
	if err != nil {
		return nil, 0, fmt.Errorf("%w: index: %v", ErrUnavailable, err)
	}
	var cand []ports.Chunk
	seen := map[string]bool{}
	for _, c := range latest(chunks) {
		k := c.Kind + ":" + c.SourceID
		if seen[k] || c.Rebuilt || c.Seen.Before(since) {
			continue
		}
		if isDecision(c) || strings.Contains(c.SourceID, "/updates/") {
			seen[k] = true
			cand = append(cand, c)
		}
	}
	if len(cand) == 0 {
		return nil, 0, nil
	}
	who, err := x.Agent.who(ctx, s)
	if err != nil {
		return nil, 0, err
	}
	res, err := retrieve.Allowed(ctx, s, who, x.Agent.Auth, cand, len(cand))
	if err != nil {
		return nil, 0, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	var out []ports.Chunk
	got := map[string]bool{}
	for _, c := range res.Context {
		k := c.Kind + ":" + c.SourceID
		if got[k] {
			continue
		}
		got[k] = true
		if c.Title == "" {
			c.Title = c.SourceID
		}
		out = append(out, c)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Seen.After(out[j].Seen) })
	hidden := 0
	for k := range seen {
		if !got[k] {
			hidden++
		}
	}
	return out, hidden, nil
}

var (
	solvedCueRe = regexp.MustCompile(`(?i)\b(decided|agreed|solved|fixed|resolved|closed|done)\b`)
	anyWordRe   = regexp.MustCompile(`[\p{L}\p{N}]+`)
	stopWords   = map[string]bool{"that": true, "this": true, "with": true, "from": true, "have": true, "will": true, "they": true, "were": true,
		"what": true, "when": true, "there": true, "their": true, "about": true, "would": true, "should": true, "could": true, "into": true}
)

// contentWords are a text's words of four or more letters that aren't stop words, lower
// case, each once.
func contentWords(s string) []string {
	var out []string
	seen := map[string]bool{}
	for _, w := range anyWordRe.FindAllString(strings.ToLower(s), -1) {
		if utf8.RuneCountInString(w) < 4 || stopWords[w] || seen[w] {
			continue
		}
		seen[w] = true
		out = append(out, w)
	}
	return out
}

// SolvedIn says whether a transcript has a sentence that says something was decided,
// solved or fixed and holds at least three in five of an issue's words (and two or more).
// It only proposes; a steward confirms (SB-6607).
func SolvedIn(issue, transcript string) bool {
	want := contentWords(issue)
	if len(want) < 2 {
		return false
	}
	for _, sent := range regexp.MustCompile(`[.!?\n]+`).Split(transcript, -1) {
		if !solvedCueRe.MatchString(sent) {
			continue
		}
		have := map[string]bool{}
		for _, w := range contentWords(sent) {
			have[w] = true
		}
		n := 0
		for _, w := range want {
			if have[w] {
				n++
			}
		}
		if n >= 2 && n*5 >= len(want)*3 {
			return true
		}
	}
	return false
}

// ProposeSolved reads a meeting's transcript (doc, KIND:ID, its whole text as s may open
// it) against space name's open issues and marks each one it seems to solve as proposed,
// for a steward to confirm; it returns how many it marked.
func (x Stewards) ProposeSolved(ctx context.Context, s tenancy.Scope, name, doc, text string) (int, error) {
	qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(name))
	if err != nil {
		return 0, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	n := 0
	now := x.Now().UTC()
	for _, q := range qs {
		if q.Issue == nil || q.Issue.Solved != nil || q.Issue.Proposed != nil || !SolvedIn(q.Question, text) {
			continue
		}
		if _, err := x.Store.UpdateStewardQuestion(ctx, x.Agent.Tenant, q.ID, func(q *StewardQuestion) error {
			if q.Issue != nil && q.Issue.Solved == nil {
				q.Issue.Proposed = &IssueSolved{Decision: doc, At: now}
			}
			return nil
		}); err != nil {
			return n, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
		}
		if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: q.ID, State: "proposed",
			Reason: "a meeting transcript proposed the issue solved", Space: name}); err != nil {
			return n, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
		}
		n++
	}
	return n, nil
}

// Transcript reads a document's whole text as s, for the meeting's loop: "" when any of
// it is closed to them.
func (x Stewards) Transcript(ctx context.Context, s tenancy.Scope, c ports.Chunk) (string, error) {
	text, ok, err := x.Agent.wholeDoc(ctx, s, c)
	if err != nil || !ok {
		return "", err
	}
	return text, nil
}
