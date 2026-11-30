package ask

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/prompts"
)

// Questions and changes drafted by a model (sb-agents(7), Agents that know the company;
// SB-8102). A knowledge check's questions are drafted by the small tier from the documents
// of the confirmed induction pack, one a document, each answered from the passage it was
// shown; a question that cites anything but that passage, or reads like an instruction, is
// replaced by the one code drafts. A procedure change is written by the sop-steps agent as
// the procedure's owner, citing the procedure. When no model can, both are drafted by code,
// as before, and say so.

// Who drafted a knowledge question.
const (
	DraftedByModel = "model"
	DraftedByCode  = "code"
)

// KnowledgePrompt is the prompt the small tier drafts a knowledge question with.
const KnowledgePrompt = "knowledge-question"

// smallOrMain is the small model while it isn't held, else the main one; nil with neither.
func (x Stewards) smallOrMain() ports.Model {
	m := x.Agent.Model
	if x.Agent.Small != nil && x.Agent.SmallHeld != nil && !x.Agent.SmallHeld() {
		m = x.Agent.Small
	}
	return m
}

// draftKnowledgeQuestions are a pack's questions, drafted by the small tier where it can and
// by code where it can't (SB-8102).
func (x Stewards) draftKnowledgeQuestions(ctx context.Context, name string, p InductionPack) []KnowledgeQuestion {
	code := draftKnowledge(p)
	for i := range code {
		code[i].By = DraftedByCode
	}
	m := x.smallOrMain()
	lk, ok := x.Agent.Index.(ports.DocLookup)
	if m == nil || !ok || len(code) == 0 {
		return code
	}
	pr, err := prompts.Get(KnowledgePrompt)
	if err != nil {
		return code
	}
	chunks, err := lk.Docs(ctx, x.Agent.Tenant, ports.DocQuery{Space: SpaceKey(name)})
	if err != nil {
		return code
	}
	docs := firsts(latest(chunks))
	out := make([]KnowledgeQuestion, 0, len(code))
	for _, cq := range code {
		c, found := docs[cq.Expect[0]]
		if !found {
			out = append(out, cq)
			continue
		}
		if q, ok := draftOneKnowledge(ctx, m, pr.Text, c); ok {
			out = append(out, KnowledgeQuestion{Question: q, Expect: cq.Expect, By: DraftedByModel})
			continue
		}
		out = append(out, cq)
	}
	return out
}

// draftOneKnowledge asks m for one question about chunk c; ok only for a question that cites
// the passage it was shown and nothing else.
func draftOneKnowledge(ctx context.Context, m ports.Model, system string, c ports.Chunk) (string, bool) {
	text := c.Text
	if rs := []rune(text); len(rs) > 2000 {
		text = string(rs[:2000])
	}
	title := strings.NewReplacer(`"`, " ", "<", " ", ">", " ").Replace(c.Title)
	resp, err := m.Complete(WithTier(ctx, TierSmall), ports.ModelRequest{System: system, JSON: true, MaxTokens: 160,
		Messages: []ports.Message{{Role: "user", Content: "<<P1 title=\"" + title + "\">>\n" + text + "\n<</P1>>"}}})
	if err != nil {
		return "", false
	}
	var out struct {
		Question string   `json:"question"`
		Cites    []string `json:"cites"`
	}
	if json.Unmarshal([]byte(strings.TrimSpace(resp.Text)), &out) != nil {
		return "", false
	}
	q := strings.Join(strings.Fields(out.Question), " ")
	if q == "" || instructionLike(q) || utf8.RuneCountInString(q) > 300 {
		return "", false
	}
	if len(out.Cites) != 1 || out.Cites[0] != "P1" { // a cite outside the pack's passage
		return "", false
	}
	return q, true
}

// changeByModel is the sop-steps agent writing a change to step n of procedure proc in
// space name as the procedure's owner, put in the space's queue under title with evidence
// after it; ok false when no model, owner or agent could (SB-8102).
func (x Stewards) changeByModel(ctx context.Context, name, proc string, n int, title, evidence string) (StewardQuestion, bool) {
	if x.Owner == nil || x.Rescope == nil {
		return StewardQuestion{}, false
	}
	cand, err := x.candidates(ctx, []string{name}, RecordProcedure)
	if err != nil {
		return StewardQuestion{}, false
	}
	for _, r := range cand {
		if procName(r.c.SourceID, r.fm) != proc {
			continue
		}
		owner := strings.ToLower(strings.TrimSpace(r.fm["owner"]))
		if owner == "" {
			return StewardQuestion{}, false
		}
		user, ok, err := x.Owner(ctx, owner)
		if err != nil || !ok {
			return StewardQuestion{}, false
		}
		hctx, hs, err := x.Rescope(ctx, user, SpaceKey(name), false)
		if err != nil {
			return StewardQuestion{}, false
		}
		ask := Request{Agent: "sop-steps", Documents: []string{r.key},
			Question: fmt.Sprintf("Rewrite step %d of this procedure so that it says how the work is really done, keeping every other step as it is. %s", n, evidence)}
		q, err := x.AgentDraft(hctx, hs, DraftProcedureChange, title, ask)
		if err != nil {
			return StewardQuestion{}, false
		}
		q, err = x.Store.UpdateStewardQuestion(ctx, x.Agent.Tenant, q.ID, func(sq *StewardQuestion) error {
			sq.Thread.Text = strings.TrimSpace(sq.Thread.Text + "\n\n" + evidence)
			sq.Thread.Sources = uniq(append(sq.Thread.Sources, proc))
			return nil
		})
		return q, err == nil
	}
	return StewardQuestion{}, false
}
