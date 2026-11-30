package ask

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/tenancy"
)

// A role changes hands (SB-6705) and procedures that drift (SB-6706).

// DraftRoleBrief is a role handover brief's draft kind, and AgentRoleBrief its mark: code,
// not a model, drafted it.
const (
	DraftRoleBrief = "role-handover"
	AgentRoleBrief = "role-handover"
)

// HandOver records that role in space name changed hands now: each new holder gets a brief
// in their own queue, drafted by code as them from what they can open (the role itself,
// the procedures with its steps, its open steps and questions, the metrics it owns), and
// when someone left the role the space's stewards get an offer to move its open items.
// Nothing about the old holders' own asks or memory is read (LAW-30).
func (x Stewards) HandOver(ctx context.Context, name, role string, from, to []string, scopeOf func(email string) (tenancy.Scope, bool)) error {
	for _, email := range to {
		s, ok := scopeOf(email)
		if !ok {
			continue
		}
		text, sources, err := x.roleBrief(ctx, s, name, role)
		if err != nil {
			return err
		}
		sq := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: s.User(), Question: firstLine("You now hold the role " + role + " in " + name),
			Space: PersonKey(s.User()), At: x.Now().UTC(), Thread: &SavedThread{Text: text, Agent: AgentRoleBrief, Kind: DraftRoleBrief, Release: x.Agent.Release, Sources: sources}}
		if _, err := x.Audit.Write(ctx, audit.Event{Actor: s.User(), Kind: "access", Subject: sq.ID, State: "drafted",
			PayloadSHA256: hashOf(text), Reason: "role handover brief for " + role, Space: name}); err != nil {
			return fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
		}
		if err := x.Store.PutStewardQuestion(ctx, sq); err != nil {
			return fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
		}
	}
	for _, email := range from { // SB-8206: what only the leaver knows, while they are still here
		if s, ok := scopeOf(email); ok {
			if err := x.draftCapture(ctx, s, name, role, email); err != nil {
				return err
			}
		}
	}
	if len(from) == 0 || len(to) == 0 {
		return nil
	}
	if _, _, ok := x.Facts(SpaceKey(name)); !ok {
		return nil
	}
	sq := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: IssueAsker, Question: firstLine("The role " + role + " changed hands: move its open items?"),
		Space: SpaceKey(name), At: x.Now().UTC(), Handover: &RoleHandover{Role: role, From: from, To: to, At: x.Now().UTC()}}
	if _, err := x.Audit.Write(ctx, audit.Event{Actor: IssueAsker, Kind: "access", Subject: sq.ID, State: "offered",
		Reason: "role " + role + " changed hands", Space: name}); err != nil {
		return fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
	}
	return x.Store.PutStewardQuestion(ctx, sq)
}

// roleBrief is a role's handover brief as s may see it, and the documents it names.
func (x Stewards) roleBrief(ctx context.Context, s tenancy.Scope, name, role string) (string, []string, error) {
	var b agendaBuilder
	const (
		secRole  = "The role"
		secProc  = "Procedures with its steps"
		secOpen  = "Open steps and questions"
		secOwned = "Metrics it owns"
	)
	if c, ok, err := x.roleChunk(ctx, name, role); err != nil {
		return "", nil, err
	} else if ok {
		if open, err := x.Agent.openAll(ctx, s, []string{c.Kind + ":" + c.SourceID}); err != nil {
			return "", nil, err
		} else if open {
			t := titleOrID(c)
			b.line(secRole, "- "+t, t)
			b.source(c.Kind + ":" + c.SourceID)
		}
	}
	procs, err := x.candidates(ctx, []string{name}, RecordProcedure)
	if err != nil {
		return "", nil, err
	}
	open, hidden, err := x.Agent.allowedRecords(ctx, s, procs)
	if err != nil {
		return "", nil, err
	}
	closed := 0
	for _, r := range open {
		text, whole, err := x.Agent.wholeDoc(ctx, s, r.c)
		if err != nil {
			return "", nil, err
		}
		if !whole {
			closed++
			continue
		}
		steps, _ := ParseProcedure(text)
		n := 0
		for _, st := range steps {
			if st.Role == role {
				n++
			}
		}
		if n > 0 {
			t := titleOrID(r.c)
			b.line(secProc, fmt.Sprintf("- %s: %d of its steps", t, n), t)
			b.source(r.key)
		}
	}
	b.counted(secProc, hidden+closed, "procedure")
	steps, questions := 0, 0
	if x.Actions != nil {
		as, err := x.Actions.ActionsIn(ctx, x.Agent.Tenant, name)
		if err != nil {
			return "", nil, fmt.Errorf("%w: actions: %v", ErrUnavailable, err)
		}
		for _, a := range as {
			if a.Role == role && a.DoneAt == nil {
				steps++
			}
		}
	}
	qs, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, SpaceKey(name))
	if err != nil {
		return "", nil, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	for _, q := range qs {
		if q.Role != nil && q.Role.Name == role && q.Reply == nil {
			questions++
		}
	}
	if steps+questions > 0 {
		b.line(secOpen, fmt.Sprintf("- %d open procedure steps and %d open questions sent to the role", steps, questions), "")
	}
	metrics, err := x.candidates(ctx, []string{name}, RecordMetric)
	if err != nil {
		return "", nil, err
	}
	ms, _, err := x.Agent.allowedRecords(ctx, s, metrics)
	if err != nil {
		return "", nil, err
	}
	for _, r := range ms {
		if m, _, _ := ParseMetric(r.c.Text); RoleOf(m.Owner) == role {
			t := titleOrID(r.c)
			b.line(secOwned, "- "+t, t)
			b.source(r.key)
		}
	}
	text := b.textOf([]string{secRole, secProc, secOpen, secOwned})
	if text == "" {
		text = "Nothing is recorded for this role yet that you can open."
	}
	return text, b.sources, nil
}

func titleOrID(c ports.Chunk) string {
	if c.Title != "" {
		return c.Title
	}
	return c.SourceID
}

// ProposeStepEdits puts a suggested edit to procedure c in its owner's own queue for each
// step in steps that drifted (SB-6706), once a version and step: the runs' counts and the
// notes people left are the evidence. Nothing is written to the procedure.
func (x Stewards) ProposeStepEdits(ctx context.Context, c ports.Chunk, steps []int, notes map[int][]string) (int, error) {
	if c.Owner == "" || x.Owner == nil || len(steps) == 0 {
		return 0, nil
	}
	owner, ok, err := x.Owner(ctx, c.Owner)
	if err != nil || !ok {
		return 0, err
	}
	queue, err := x.Store.StewardQueue(ctx, x.Agent.Tenant, PersonKey(owner))
	if err != nil {
		return 0, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
	}
	n := 0
	for _, st := range steps {
		doc := fmt.Sprintf("%s#step-%d", c.Cite, st)
		dup := false
		for _, q := range queue {
			dup = dup || (q.Thread != nil && q.Thread.Kind == DraftEdit && q.Thread.Doc == doc)
		}
		if dup {
			continue
		}
		text := fmt.Sprintf("Step %d was skipped or done differently in at least %d of the last %d runs.", st, DriftEvery, DriftRuns)
		if ns := notes[st]; len(ns) > 0 {
			text += " Notes left on it: " + strings.Join(ns, "; ")
		}
		sq := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: owner, Question: firstLine(fmt.Sprintf("Suggested edit to %s, step %d", titleOrID(c), st)),
			Space: PersonKey(owner), At: x.Now().UTC(), Thread: &SavedThread{Text: text, Agent: "procedure-drift", Kind: DraftEdit, Doc: doc, Release: x.Agent.Release,
				Sources: []string{c.Kind + ":" + c.SourceID}}}
		if _, err := x.Audit.Write(ctx, audit.Event{Actor: IssueAsker, Kind: "access", Subject: sq.ID, State: "drafted",
			PayloadSHA256: hashOf(text), Reason: "procedure step drifted", Space: PersonKey(owner)}); err != nil {
			return n, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
		}
		if err := x.Store.PutStewardQuestion(ctx, sq); err != nil {
			return n, fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
		}
		n++
	}
	return n, nil
}

// DriftNotes are the notes left on each step of doc's runs, newest first, at most 3 a step.
func DriftNotes(as []Action, doc string) map[int][]string {
	sorted := append([]Action(nil), as...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].At.After(sorted[j].At) })
	out := map[int][]string{}
	for _, a := range sorted {
		if a.Doc == doc && a.Run != "" && a.Note != "" && len(out[a.Step]) < 3 {
			out[a.Step] = append(out[a.Step], a.Note)
		}
	}
	return out
}
