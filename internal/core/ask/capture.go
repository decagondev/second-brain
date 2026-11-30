package ask

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/tenancy"
)

// Capture it before they leave (sb-agents(7), Proven, and what's missing; SB-8206). When a
// role changes hands, each holder who left it and is still here gets up to MaxCapture
// questions in their own queue, drafted by code from what the role is missing: its duties
// with nothing written down (SB-7802), what its agents had nothing to go on (SB-8205), and
// the questions agents asked them on its work (SB-7907). They answer in the web app while
// their access lasts (LAW-12 is unchanged). An answer becomes a note draft for the space's
// stewards only when they confirm it, asked by them (LAW-30); declining drafts nothing.

// MaxCapture is how many questions a leaver is asked at most.
const MaxCapture = 10

// DraftCaptured is a note drafted from a leaver's confirmed answer.
const DraftCaptured = "captured"

// Capture is the questions put to a holder leaving a role.
type Capture struct {
	Space     string            `json:"space"`
	Role      string            `json:"role"`
	Questions []CaptureQuestion `json:"questions"`
	Declined  bool              `json:"declined,omitempty"`
	Answered  *time.Time        `json:"answered,omitempty"`
	Drafted   int               `json:"drafted,omitempty"`
}

// CaptureQuestion is one question, and where it came from.
type CaptureQuestion struct {
	N        int    `json:"n"`
	Question string `json:"question"`
	From     string `json:"from"` // gap, missing or asked
}

// captureQuestions are the questions for a holder (by email) leaving role in space name.
func (x Stewards) captureQuestions(ctx context.Context, name string, m RoleMeta, email string) ([]CaptureQuestion, error) {
	var out []CaptureQuestion
	add := func(q, from string) {
		q = firstLine(q)
		if q == "" || len(out) >= MaxCapture {
			return
		}
		for _, have := range out {
			if strings.EqualFold(have.Question, q) {
				return
			}
		}
		out = append(out, CaptureQuestion{N: len(out) + 1, Question: q, From: from})
	}
	lines, err := x.coverage(ctx, name, m)
	if err != nil {
		return nil, err
	}
	for _, l := range lines {
		if l.Gap {
			add("How is \""+l.Text+"\" done in the "+m.Name+" role?", "gap")
		}
	}
	now := x.Now().UTC()
	ms, err := x.missing(ctx, name, now.AddDate(0, 0, -60), now.Add(time.Second))
	if err != nil {
		return nil, err
	}
	for _, l := range ms {
		if l.Role != m.Name {
			continue
		}
		for _, q := range l.Questions {
			add(q, "missing")
		}
	}
	if x.Work != nil {
		items, err := x.Work.WorkIn(ctx, x.Agent.Tenant, name)
		if err != nil {
			return nil, fmt.Errorf("%w: work: %v", ErrUnavailable, err)
		}
		for _, w := range items {
			if w.Role != m.Name || !contains(lowerAll(w.WaitsOn), strings.ToLower(email)) {
				continue
			}
			for _, a := range w.Answered {
				add(a.Question, "asked")
			}
		}
	}
	return out, nil
}

func lowerAll(xs []string) []string {
	out := make([]string, len(xs))
	for i, x := range xs {
		out[i] = strings.ToLower(x)
	}
	return out
}

// draftCapture puts the capture questions for s, who left role in space name, in their own
// queue; nothing when there is nothing to ask.
func (x Stewards) draftCapture(ctx context.Context, s tenancy.Scope, name, role, email string) error {
	m, _, found, err := x.roleMeta(ctx, name, role)
	if err != nil || !found {
		return err
	}
	qs, err := x.captureQuestions(ctx, name, m, email)
	if err != nil || len(qs) == 0 {
		return err
	}
	sq := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: RuleAsker, Space: PersonKey(s.User()), At: x.Now().UTC(),
		Question: firstLine("Before you leave " + role + " in " + name + ": what only you know"),
		Capture:  &Capture{Space: name, Role: role, Questions: qs}}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: RuleAsker, Kind: "access", Subject: sq.ID, State: "offered",
		Reason: "capture before leaving " + role, Space: name}); err != nil {
		return fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return x.Store.PutStewardQuestion(ctx, sq)
}

// CaptureView is one capture as its leaver sees it.
type CaptureView struct {
	ID        string            `json:"id"`
	Space     string            `json:"space"`
	Role      string            `json:"role"`
	Questions []CaptureQuestion `json:"questions"`
}

// MyCaptures are s's open captures.
func (x Stewards) MyCaptures(ctx context.Context, s tenancy.Scope) ([]CaptureView, error) {
	if err := s.Check(); err != nil || s.Tenant() != x.Agent.Tenant {
		return nil, ErrNotMember
	}
	qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, PersonKey(s.User()))
	if err != nil {
		return nil, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	out := []CaptureView{}
	for _, q := range qs {
		if c := q.Capture; c != nil && !c.Declined && c.Answered == nil {
			out = append(out, CaptureView{ID: q.ID, Space: c.Space, Role: c.Role, Questions: c.Questions})
		}
	}
	return out, nil
}

// CaptureAnswer is one confirmed answer.
type CaptureAnswer struct {
	N    int    `json:"n"`
	Text string `json:"text"`
}

// CaptureRequest is POST /v1/me/capture/ID: the answers s confirms, or decline.
type CaptureRequest struct {
	Answers []CaptureAnswer `json:"answers"`
	Decline bool            `json:"decline,omitempty"`
}

// AnswerCapture is s confirming answers to their capture id (each becomes a note draft for
// the space's stewards, asked by s), or declining it (nothing is drafted).
func (x Stewards) AnswerCapture(ctx context.Context, s tenancy.Scope, id string, req CaptureRequest) (CaptureView, int, error) {
	if err := s.Check(); err != nil || s.Tenant() != x.Agent.Tenant {
		return CaptureView{}, 0, ErrNotMember
	}
	qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, PersonKey(s.User()))
	if err != nil {
		return CaptureView{}, 0, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	var c *Capture
	for _, q := range qs {
		if q.ID == id && q.Capture != nil {
			c = q.Capture
		}
	}
	if c == nil {
		return CaptureView{}, 0, ErrNotFound
	}
	if c.Declined || c.Answered != nil {
		return CaptureView{}, 0, fmt.Errorf("%w: this was answered or declined already", ErrInvalid)
	}
	view := CaptureView{ID: id, Space: c.Space, Role: c.Role, Questions: c.Questions}
	now := x.Now().UTC()
	if req.Decline {
		_, err := x.Store.UpdateStewardQuestion(ctx, x.Agent.Tenant, id, func(q *StewardQuestion) error {
			q.Capture.Declined = true
			return nil
		})
		return view, 0, err
	}
	asked := map[int]string{}
	for _, q := range c.Questions {
		asked[q.N] = q.Question
	}
	drafted := 0
	for _, a := range req.Answers {
		text := strings.TrimSpace(a.Text)
		q, ok := asked[a.N]
		if !ok || text == "" {
			continue
		}
		if utf8.RuneCountInString(text) > MaxReply {
			return view, drafted, fmt.Errorf("%w: an answer is at most %d characters", ErrInvalid, MaxReply)
		}
		sq := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: s.User(), Space: SpaceKey(c.Space), At: now, Question: firstLine(q),
			Thread: &SavedThread{Kind: DraftCaptured, Text: text}}
		if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: sq.ID, State: "drafted",
			PayloadSHA256: hashOf(text), Reason: "captured before leaving " + c.Role, Space: c.Space}); err != nil {
			return view, drafted, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
		}
		if err := x.Store.PutStewardQuestion(ctx, sq); err != nil {
			return view, drafted, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
		}
		drafted++
	}
	_, err = x.Store.UpdateStewardQuestion(ctx, x.Agent.Tenant, id, func(q *StewardQuestion) error {
		q.Capture.Answered, q.Capture.Drafted = &now, drafted
		return nil
	})
	return view, drafted, err
}
