package ask

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"example.com/second-brain/internal/core/answer"
	"example.com/second-brain/internal/core/ingest"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/retrieve"
	"example.com/second-brain/internal/core/tenancy"
)

// Search (sb-ask(3), Search, exactly; SB-1701): the ask path's validation, retrieval, space
// checks and live ACL batch, stopped before the composer. No model call, so no budget.
const (
	MaxResults = 20
	SnippetLen = 300
	// AgentSearch is the agent name a search's trace carries, so reports count it apart.
	AgentSearch = "search"
	// AgentEval is the agent name an eval case's run carries (SB-2204).
	AgentEval = "eval"
)

// SearchRequest is GET /v1/search.
type SearchRequest struct {
	Query   string
	Sources []string
	// Types and SinceDays narrow the results after every check (SB-2404); none is all.
	Types     []string
	SinceDays int
	// Owner keeps only that owner's documents, after every check (SB-3306); with no Query
	// it lists them.
	Owner string
	// Verified keeps only notes and documents with a live review mark (SB-3602).
	Verified bool
}

// Types are the document types search filters by (SB-2404), from a file's extension.
var Types = map[string][]string{
	"pdf": {".pdf"}, "doc": {".docx", ".doc", ".odt", ".rtf"}, "sheet": {".xlsx", ".xls", ".ods", ".csv"},
	"slides": {".pptx", ".ppt", ".odp"}, "web": {".html", ".htm"}, "text": {".txt", ".md"}, "image": {".png", ".jpg", ".jpeg", ".webp"}, "transcript": {".vtt", ".srt", ".mp3", ".m4a", ".wav", ".mp4", ".webm"}, // SB-6102: a recording, transcribed
	"decision": nil, "goal": nil, "other": nil,
}

// MaxSinceDays bounds since=.
const MaxSinceDays = 365

// TypeOf is a document's type: by the extension on its source id, else on its title. A
// Google Meet transcript in Drive is a transcript by its title (SB-5306).
func TypeOf(c ports.Chunk) string {
	if IsMeetTranscript(c.Title) {
		return "transcript"
	}
	for _, name := range []string{c.SourceID, c.Title} {
		ext := strings.ToLower(path.Ext(name))
		if ext == "" {
			continue
		}
		for t, exts := range Types {
			for _, e := range exts {
				if e == ext {
					return t
				}
			}
		}
	}
	return "other"
}

// keep reports whether a chunk that passed every check passes the filters too.
func (r SearchRequest) keep(c ports.Chunk, now time.Time) bool {
	if len(r.Types) > 0 {
		want := TypeOf(c)
		found := false
		for _, t := range r.Types {
			found = found || t == want || (t == "decision" && isDecision(c)) || (t == "goal" && isGoal(c))
		}
		if !found {
			return false
		}
	}
	if r.SinceDays > 0 {
		if c.Seen.IsZero() || now.Sub(c.Seen) > time.Duration(r.SinceDays)*24*time.Hour {
			return false
		}
	}
	return true
}

// Result is one document a search found, which the asker may open now.
type Result struct {
	Cite    string         `json:"cite"`
	Title   string         `json:"title,omitempty"`
	URL     string         `json:"url,omitempty"`
	Owner   *answer.Person `json:"owner,omitempty"`
	AgeDays *int           `json:"age_days,omitempty"`
	Snippet string         `json:"snippet"`
	Flags   []string       `json:"flags"`
	Spaces  []string       `json:"spaces,omitempty"`
	Label   string         `json:"label,omitempty"`
	// Mine is the asker being the document's current owner at the source (SB-3106).
	Mine bool `json:"mine,omitempty"`
	// GeneratedBy and ApprovedBy mark a note an agent drafted (SB-4706, LAW-28).
	GeneratedBy string `json:"generated_by,omitempty"`
	// ReadBy says a model read the passage from a scan, an image or a recording (SB-6101).
	ReadBy     string `json:"read_by,omitempty"`
	ApprovedBy string `json:"approved_by,omitempty"`
}

// SearchResponse is the 200 body of GET /v1/search.
type SearchResponse struct {
	Trace   string   `json:"trace"`
	Release string   `json:"release"`
	Results []Result `json:"results"`
	Refused int      `json:"refused"`
	// Terms are the glossary entries the query used (SB-2203); never kept in the trace.
	Terms []Term `json:"terms,omitempty"`
}

// Search finds documents for the scope's user.
func (a Agent) Search(ctx context.Context, s tenancy.Scope, req SearchRequest) (SearchResponse, error) {
	if err := s.Check(); err != nil || s.Tenant() != a.Tenant {
		return SearchResponse{}, fmt.Errorf("%w: no valid scope for this cell", ErrInvalid)
	}
	q := strings.TrimSpace(req.Query)
	req.Owner = strings.ToLower(strings.TrimSpace(req.Owner))
	if req.Owner != "" && (len(req.Owner) > 254 || !strings.Contains(req.Owner, "@")) {
		return SearchResponse{}, fmt.Errorf("%w: owner is an email", ErrInvalid)
	}
	listDecisions := q == "" && req.Owner == "" && wantsDecisions(req.Types) && s.Space() != "" && s.Space() != "company" // SB-3702
	if (q == "" && req.Owner == "" && !listDecisions) || utf8.RuneCountInString(q) > MaxQuestion {
		return SearchResponse{}, fmt.Errorf("%w: q must be 1 to %d characters", ErrInvalid, MaxQuestion)
	}
	for _, k := range req.Sources {
		if !Kinds[k] {
			return SearchResponse{}, fmt.Errorf("%w: unknown source kind %q", ErrInvalid, k)
		}
	}
	for _, t := range req.Types {
		if _, ok := Types[t]; !ok {
			return SearchResponse{}, fmt.Errorf("%w: unknown type %q (pdf, doc, sheet, slides, web, text, transcript, decision, goal, other)", ErrInvalid, t)
		}
	}
	if req.SinceDays < 0 || req.SinceDays > MaxSinceDays {
		return SearchResponse{}, fmt.Errorf("%w: since is 1 to %d days", ErrInvalid, MaxSinceDays)
	}
	if a.Killed == nil || a.Killed(ctx) || spaceKilled(a.SpaceKilled, s) {
		return SearchResponse{}, ErrKilled
	}
	var res retrieve.Result
	var terms []Term
	var err error
	switch {
	case listDecisions:
		res, err = a.spaceDecisions(ctx, s)
	case q == "":
		res, err = a.ownerDocs(ctx, s, req.Owner)
	default:
		res, terms, err = a.retrieve(withVerified(ctx, req.Verified), s, q, req.Sources, retrieve.Candidates)
	}
	if err != nil {
		return SearchResponse{}, err
	}
	if q == "" && req.Verified {
		res.Context = a.onlyVerified(ctx, res.Context) // SB-3602
	}
	if wantsDecisions(req.Types) {
		sort.SliceStable(res.Context, func(i, j int) bool { return res.Context[i].Seen.After(res.Context[j].Seen) }) // newest first
	}
	trace := a.NewID("tr_")
	out := SearchResponse{Trace: trace, Release: a.Release, Results: []Result{}, Refused: res.Refused, Terms: terms}
	own := a.owners()
	shown := map[string]bool{}
	now := a.Now()
	mine := a.addresses(ctx, s)
	for _, c := range res.Context {
		k := c.Kind + ":" + c.SourceID
		if shown[k] || len(out.Results) == MaxResults || !req.keep(c, now) {
			continue
		}
		r := a.result(ctx, own, c)
		if req.Owner != "" && (r.Owner == nil || !strings.EqualFold(r.Owner.Email, req.Owner)) {
			continue // the owner as shown, so one who isn't one active user matches nothing
		}
		shown[k] = true
		r.Mine = c.Owner != "" && mine[strings.ToLower(c.Owner)]
		out.Results = append(out.Results, r)
	}
	h := sha256.Sum256([]byte(q))
	t := Trace{ID: trace, Tenant: a.Tenant, User: s.User(), Space: s.Space(), At: a.Now(), QuerySHA256: hex.EncodeToString(h[:]),
		Response: Response{Trace: trace, Release: a.Release, Refused: res.Refused, Agent: AgentSearch, People: []PersonRef{},
			Answer: Answer{Claims: []answer.Claim{}}},
		Decisions: res.Decisions}
	if err := a.Store.PutTrace(ctx, t); err != nil {
		return SearchResponse{}, fmt.Errorf("%w: traces: %v", ErrUnavailable, err) // no trace, no results
	}
	if a.Metrics != nil {
		a.Metrics.Add("sb_searches_total", "Searches without the model.", map[string]string{"tenant": a.Tenant}, 1)
	}
	return out, nil
}

func (a Agent) result(ctx context.Context, own *owners, c ports.Chunk) Result {
	r := Result{Cite: c.Cite, Title: c.Title, Owner: own.of(ctx, c), Snippet: snippet(ingest.Shown(c.Text, c.Flags)), Flags: c.Flags, Label: c.Label,
		GeneratedBy: c.GeneratedBy, ApprovedBy: c.ApprovedBy, ReadBy: c.ReadBy}
	if r.Flags == nil {
		r.Flags = []string{}
	}
	if a.Link != nil {
		r.URL = a.Link(c)
	}
	for _, id := range c.Spaces {
		r.Spaces = append(r.Spaces, strings.TrimPrefix(id, "spc_"))
	}
	if d, ok := ageDays(c.Seen, a.Now()); ok {
		r.AgeDays = &d
	}
	return r
}

// retrieve runs retrieval and the live check for one query, up to budget allowed chunks.
func (a Agent) retrieve(ctx context.Context, s tenancy.Scope, q string, sources []string, budget int) (retrieve.Result, []Term, error) {
	wide, terms := expand(q, a.glossaryOf(s)) // the space's own terms only (SB-2203)
	var emails []string
	if a.Emails != nil {
		e, err := a.Emails(ctx, s.User())
		if err != nil {
			return retrieve.Result{}, nil, fmt.Errorf("%w: directory: %v", ErrUnavailable, err)
		}
		emails = e
	}
	query := ports.Query{Text: q, Kinds: sources, Docs: docsOf(ctx)}
	if a.exactOn(ctx, s.Space()) { // SB-6305
		ph, ids := exactTerms(q)
		query.Exact = append(append([]string{}, ph...), ids...)
	}
	for _, t := range terms {
		query.Also = append(query.Also, t.Means)
	}
	if earlier, into := earlierOf(ctx); len(earlier) > 0 { // SB-6301: a follow-up keeps its subject
		if rw := a.rewrite(ctx, q, earlier, terms); rw != "" {
			query.Also = append(query.Also, rw)
			wide += "\n" + rw
			if into != nil {
				*into = rw
			}
		}
	}
	if tr := a.translations(ctx, q, terms); len(tr) > 0 { // SB-6103: also in the cell's other languages
		query.Also = append(query.Also, tr...)
		wide += "\n" + strings.Join(tr, "\n")
		if into, ok := ctx.Value(translatedKey{}).(*[]string); ok {
			*into = tr
		}
	}
	query.Prefix = noVector(ctx)             // SB-6403: typing, so the last word is a prefix
	if a.Embedder != nil && !noVector(ctx) { // SB-6403: typing needs no embedding
		vs, err := a.Embedder.Embed(ctx, []string{wide})
		if err != nil || len(vs) != 1 {
			return retrieve.Result{}, nil, fmt.Errorf("%w: embedder", ErrUnavailable)
		}
		query.Vector = vs[0]
	}
	who := ports.UserRef{ID: s.User()}
	if len(emails) > 0 {
		who.Email = emails[0]
	}
	step(ctx, Step{Step: StepSearching, Count: a.sourceCount(sources)}) // SB-6401
	res, err := retrieve.ContextUpTo(ctx, s, who, emails, a.Index, a.Auth, query, budget)
	if err != nil {
		return retrieve.Result{}, nil, fmt.Errorf("%w: index: %v", ErrUnavailable, err)
	}
	if res.Context, err = a.dropRetired(ctx, s, res.Context); err != nil { // SB-2801
		return retrieve.Result{}, nil, err
	}
	if res.Context, err = a.dropHeld(ctx, s, res.Context); err != nil { // SB-5402: only narrows
		return retrieve.Result{}, nil, err
	}
	if res.Context, err = a.dropExcluded(ctx, s, res.Context); err != nil { // SB-5503: the person's own
		return retrieve.Result{}, nil, err
	}
	if res.Context, err = a.steered(ctx, s, res.Context); err != nil { // SB-5502: an ask's Keep and Drop, none for a search
		return retrieve.Result{}, nil, err
	}
	if verifiedOf(ctx) { // SB-3602: only narrows, after every check
		res.Context = a.onlyVerified(ctx, res.Context)
	}
	return res, terms, nil
}

// snippet is the first SnippetLen characters of a chunk, cut at a space when it can be.
func snippet(text string) string {
	rs := []rune(strings.TrimSpace(text))
	if len(rs) <= SnippetLen {
		return string(rs)
	}
	cut := SnippetLen
	for i := SnippetLen; i > SnippetLen*2/3; i-- {
		if rs[i] == ' ' {
			cut = i
			break
		}
	}
	return strings.TrimSpace(string(rs[:cut])) + "…"
}

// ageDays is whole days since seen; false when the index doesn't know.
func ageDays(seen, now time.Time) (int, bool) {
	if seen.IsZero() || now.Before(seen) {
		return 0, !seen.IsZero()
	}
	return int(now.Sub(seen) / (24 * time.Hour)), true
}

// ownerDocs is an owner's documents in the index, newest version of each, by title, checked
// live as the asker like any search (SB-3306).
func (a Agent) ownerDocs(ctx context.Context, s tenancy.Scope, owner string) (retrieve.Result, error) {
	lk, ok := a.Index.(ports.DocLookup)
	if !ok {
		return retrieve.Result{}, fmt.Errorf("%w: the index can't look up documents", ErrUnavailable)
	}
	chunks, err := lk.Docs(ctx, a.Tenant, ports.DocQuery{Owners: []string{owner}})
	if err != nil {
		return retrieve.Result{}, fmt.Errorf("%w: index: %v", ErrUnavailable, err)
	}
	chunks = latest(chunks)
	sort.SliceStable(chunks, func(i, j int) bool {
		if chunks[i].Title != chunks[j].Title {
			return chunks[i].Title < chunks[j].Title
		}
		return chunks[i].Cite < chunks[j].Cite
	})
	who, err := a.who(ctx, s)
	if err != nil {
		return retrieve.Result{}, err
	}
	res, err := retrieve.Allowed(ctx, s, who, a.Auth, chunks, len(chunks))
	if err != nil {
		return retrieve.Result{}, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	return res, nil
}

// spaceDecisions is the decisions the asker's space holds, newest version of each document,
// checked live as the asker like any search (SB-3702).
func (a Agent) spaceDecisions(ctx context.Context, s tenancy.Scope) (retrieve.Result, error) {
	lk, ok := a.Index.(ports.DocLookup)
	if !ok {
		return retrieve.Result{}, fmt.Errorf("%w: the index can't look up documents", ErrUnavailable)
	}
	chunks, err := lk.Docs(ctx, a.Tenant, ports.DocQuery{Space: s.Space()})
	if err != nil {
		return retrieve.Result{}, fmt.Errorf("%w: index: %v", ErrUnavailable, err)
	}
	top := map[string]int{}
	for _, c := range chunks {
		if k := c.Kind + ":" + c.SourceID; c.Version > top[k] {
			top[k] = c.Version
		}
	}
	var picked []ports.Chunk
	seen := map[string]bool{}
	for _, c := range chunks {
		k := c.Kind + ":" + c.SourceID
		if c.Version != top[k] || seen[k] || !isDecision(c) {
			continue
		}
		seen[k] = true
		picked = append(picked, c)
	}
	sort.SliceStable(picked, func(i, j int) bool { return picked[i].Seen.After(picked[j].Seen) })
	if len(picked) > MaxDecisions {
		picked = picked[:MaxDecisions]
	}
	who, err := a.who(ctx, s)
	if err != nil {
		return retrieve.Result{}, err
	}
	res, err := retrieve.Allowed(ctx, s, who, a.Auth, picked, len(picked))
	if err != nil {
		return retrieve.Result{}, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	return res, nil
}

// IsMeetTranscript says a title is a Google Meet transcript's: Meet names the Doc it writes
// "MEETING (DATE) - Transcript" (SB-5306).
func IsMeetTranscript(title string) bool {
	t := strings.ToLower(strings.TrimSpace(title))
	return strings.HasSuffix(t, "- transcript") && strings.Contains(t, "(")
}
