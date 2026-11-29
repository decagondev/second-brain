package ask

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"example.com/second-brain/internal/core/audit"
	"example.com/second-brain/internal/core/ingest"
	"example.com/second-brain/internal/core/tenancy"
)

// Rules agents can't break (sb-departments(7), Agents that follow the book; SB-7201,
// LAW-40): a document with type: rule names its owner, what it applies to and one check code
// can run. Every agent output is checked against the rules of its space and of every space
// above it before it is queued, shown or sent; a broken rule blocks the output, is audited
// first and goes to the rule's owner. A rule that can't be checked, and a check that can't
// be run on an output, block too (LAW-03). No model decides whether a rule was kept.

// RecordRule is a rule's record type.
const RecordRule = "rule"

// The checks a rule may name.
const (
	CheckAmountAtMost     = "amount_at_most"
	CheckNeverWords       = "never_words"
	CheckRecipientsWithin = "recipients_within"
	CheckLabelAtMost      = "label_at_most"
	CheckFieldRequired    = "field_required"
	CheckNeverAboutPerson = "never_about_person"
)

// RuleChecks are the checks, in the order they are listed.
var RuleChecks = []string{CheckAmountAtMost, CheckNeverWords, CheckRecipientsWithin, CheckLabelAtMost, CheckFieldRequired, CheckNeverAboutPerson}

// ErrRuleBlocked is an output a company rule blocked (EPERM).
var ErrRuleBlocked = errors.New("ask: a rule blocked this")

// RuleCheck is one check, read from its front matter value.
type RuleCheck struct {
	Kind    string   `json:"kind"`
	Limit   float64  `json:"limit,omitempty"`   // amount_at_most
	Percent bool     `json:"percent,omitempty"` // amount_at_most counts percentages
	Unit    string   `json:"unit,omitempty"`    // amount_at_most: the word an amount stands beside
	Words   []string `json:"words,omitempty"`   // never_words, lower case
	Domains []string `json:"domains,omitempty"` // recipients_within, lower case
	Label   string   `json:"label,omitempty"`   // label_at_most
	Field   string   `json:"field,omitempty"`   // field_required
	Raw     string   `json:"raw"`               // as written: "amount_at_most: 20% discount"
}

// Rule is one rule as the guard runs it.
type Rule struct {
	Doc       string    `json:"doc"` // KIND:ID
	Cite      string    `json:"cite"`
	Title     string    `json:"title"`
	Space     string    `json:"space"` // the space that holds it, by name
	Owner     string    `json:"owner"` // role:NAME or an email
	AppliesTo []string  `json:"applies_to"`
	Check     RuleCheck `json:"check"`
	Sentence  string    `json:"-"`
	Problems  []string  `json:"problems,omitempty"`
}

// ParseRule reads a rule's front matter and its sentence; problems say what makes it
// uncheckable, and a rule with problems blocks every output it applies to. ok is false for a
// document that isn't a rule.
func ParseRule(text string) (Rule, bool) {
	fm := frontMatter(text)
	if !strings.EqualFold(fm["type"], RecordRule) {
		return Rule{}, false
	}
	r := Rule{Owner: whoOf(fm["owner"]), AppliesTo: []string{"all"}}
	if v := listOf(fm["applies_to"]); len(v) > 0 {
		r.AppliesTo = nil
		for _, a := range v {
			r.AppliesTo = append(r.AppliesTo, strings.ToLower(a))
		}
	}
	if r.Owner == "" {
		r.Problems = append(r.Problems, "owner is missing")
	}
	var found []string
	for _, k := range RuleChecks {
		if _, ok := fm[k]; ok {
			found = append(found, k)
		}
	}
	switch len(found) {
	case 0:
		r.Problems = append(r.Problems, "it names no check code can run ("+strings.Join(RuleChecks, ", ")+")")
	case 1:
		c, err := ParseCheck(found[0], fm[found[0]])
		if err != nil {
			r.Problems = append(r.Problems, err.Error())
		}
		r.Check = c
	default:
		r.Problems = append(r.Problems, "it names "+strings.Join(found, " and ")+": one check a rule")
	}
	for _, line := range strings.Split(afterFront(text), "\n") {
		if line = strings.TrimSpace(line); line != "" && r.Sentence == "" && !strings.HasPrefix(line, "#") {
			r.Sentence = line
		}
	}
	return r, true
}

var (
	amountRuleRe = regexp.MustCompile(`^\$?(\d+(?:\.\d+)?)\s*(%?)\s*([a-z][a-z -]*)?$`)
	ruleNumberRe = regexp.MustCompile(`\$?(\d{1,3}(?:,\d{3})+|\d+)(?:\.(\d+))?\s*(%|percent\b)?`)
	emailInRe    = regexp.MustCompile(`(?i)\b[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}\b`)
	fieldNameRe  = regexp.MustCompile(`^[a-z][a-z0-9_]*(?:\.[a-z][a-z0-9_]*)*$`)
)

// ParseCheck reads one check, kind: value, in the rule language (also a procedure step's
// [check: …]); an error is a check that can't be run.
func ParseCheck(kind, value string) (RuleCheck, error) {
	kind = strings.ToLower(strings.TrimSpace(kind))
	value = strings.TrimSpace(value)
	c := RuleCheck{Kind: kind, Raw: kind + ": " + value}
	switch kind {
	case CheckAmountAtMost:
		m := amountRuleRe.FindStringSubmatch(strings.ToLower(value))
		if m == nil {
			return c, fmt.Errorf("amount_at_most %q isn't an amount and a word, such as 20%% discount", value)
		}
		c.Limit, _ = strconv.ParseFloat(m[1], 64)
		c.Percent, c.Unit = m[2] == "%", strings.TrimSpace(m[3])
	case CheckNeverWords:
		for _, w := range listOf(value) {
			c.Words = append(c.Words, strings.ToLower(w))
		}
		if len(c.Words) == 0 {
			return c, errors.New("never_words lists no words")
		}
	case CheckRecipientsWithin:
		for _, d := range listOf(value) {
			d = strings.ToLower(strings.TrimPrefix(d, "@"))
			if !strings.Contains(d, ".") {
				return c, fmt.Errorf("recipients_within %q isn't a domain", d)
			}
			c.Domains = append(c.Domains, d)
		}
		if len(c.Domains) == 0 {
			return c, errors.New("recipients_within lists no domains")
		}
	case CheckLabelAtMost:
		c.Label = strings.ToLower(value)
		if ingest.Rank(c.Label) < 0 {
			return c, fmt.Errorf("label_at_most %q isn't a label (%s)", value, strings.Join(ingest.Labels, ", "))
		}
	case CheckFieldRequired:
		c.Field = strings.ToLower(value)
		if !fieldNameRe.MatchString(c.Field) {
			return c, fmt.Errorf("field_required %q isn't a field name", value)
		}
	case CheckNeverAboutPerson:
		if !strings.EqualFold(value, "true") {
			return c, errors.New("never_about_person must be true")
		}
	default:
		return c, fmt.Errorf("%q isn't a check (%s)", kind, strings.Join(RuleChecks, ", "))
	}
	return c, nil
}

// Output is what an agent made, as the guard checks it: its words, who it goes to, its
// label and, for an action, its payload's fields. Fields nil is an output with no fields.
type Output struct {
	Agent      string
	Head       bool // the agent is a role's head (applies_to: heads)
	Text       string
	Recipients []string
	Label      string
	Fields     map[string]string
}

// RuleResult is one rule's verdict on an output.
type RuleResult struct {
	Rule   Rule   `json:"rule"`
	Broken bool   `json:"broken"`
	Near   bool   `json:"near,omitempty"` // within 10% of an amount_at_most limit
	Why    string `json:"why,omitempty"`
}

// Applies says whether r applies to an output of agent (head: the agent is a head).
func (r Rule) Applies(agent string, head bool) bool {
	for _, a := range r.AppliesTo {
		if a == "all" || a == agent || (a == "heads" && head) {
			return true
		}
	}
	return false
}

// CheckRule runs one check on an output: broken when it isn't kept or can't be checked.
func CheckRule(c RuleCheck, o Output) (broken, near bool, why string) {
	text := strings.ToLower(o.Text)
	switch c.Kind {
	case CheckAmountAtMost:
		for _, v := range amountsNear(text, c.Unit, c.Percent) {
			if v > c.Limit {
				return true, false, fmt.Sprintf("it gives %s, over %s", amountString(v, c.Percent), amountString(c.Limit, c.Percent))
			}
			if v > c.Limit*0.9 {
				near = true
			}
		}
		return false, near, ""
	case CheckNeverWords:
		for _, w := range c.Words {
			if containsWord(text, w) {
				return true, false, fmt.Sprintf("it says %q", w)
			}
		}
		return false, false, ""
	case CheckRecipientsWithin:
		for _, r := range o.Recipients {
			at := strings.LastIndex(r, "@")
			if at < 0 || !emailInRe.MatchString(r) {
				return true, false, "a recipient isn't an email, so it can't be checked"
			}
			if !contains(c.Domains, strings.ToLower(r[at+1:])) {
				return true, false, "a recipient is outside " + strings.Join(c.Domains, ", ")
			}
		}
		return false, false, ""
	case CheckLabelAtMost:
		if o.Label != "" && ingest.Rank(o.Label) < 0 {
			return true, false, "its label can't be read"
		}
		if ingest.Rank(o.Label) > ingest.Rank(c.Label) {
			return true, false, "it is labelled " + o.Label + ", above " + c.Label
		}
		return false, false, ""
	case CheckFieldRequired:
		if o.Fields == nil {
			return true, false, "it has no " + c.Field + " to check"
		}
		if strings.TrimSpace(o.Fields[c.Field]) == "" {
			return true, false, "it doesn't set " + c.Field
		}
		return false, false, ""
	case CheckNeverAboutPerson:
		if emailInRe.MatchString(o.Text) {
			return true, false, "it names a person"
		}
		return false, false, ""
	}
	return true, false, "its check can't be run" // LAW-03: unknown never passes
}

// containsWord is w in text as a whole word or phrase.
func containsWord(text, w string) bool {
	for i := 0; ; {
		j := strings.Index(text[i:], w)
		if j < 0 {
			return false
		}
		j += i
		before := j == 0 || !isWordByte(text[j-1])
		after := j+len(w) == len(text) || !isWordByte(text[j+len(w)])
		if before && after {
			return true
		}
		i = j + 1
	}
}

func isWordByte(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= '0' && b <= '9' || b == '_'
}

// amountsNear are the amounts text gives within five words of unit (anywhere, with no
// unit), percentages only when percent.
func amountsNear(text, unit string, percent bool) []float64 {
	var out []float64
	for _, m := range ruleNumberRe.FindAllStringSubmatchIndex(text, -1) {
		isPct := m[6] >= 0
		if isPct != percent {
			continue
		}
		v, err := strconv.ParseFloat(strings.ReplaceAll(text[m[2]:m[3]], ",", ""), 64)
		if err != nil {
			continue
		}
		if m[4] >= 0 {
			f, _ := strconv.ParseFloat("0."+text[m[4]:m[5]], 64)
			v += f
		}
		if unit == "" || nearWord(text, m[0], m[1], unit) {
			out = append(out, v)
		}
	}
	return out
}

// nearWord is unit within five words before start or after end.
func nearWord(text string, start, end int, unit string) bool {
	before := strings.Fields(text[:start])
	if len(before) > 5 {
		before = before[len(before)-5:]
	}
	after := strings.Fields(text[end:])
	if len(after) > 5 {
		after = after[:5]
	}
	return containsWord(strings.Join(before, " "), unit) || containsWord(strings.Join(after, " "), unit)
}

func amountString(v float64, pct bool) string {
	s := strconv.FormatFloat(v, 'f', -1, 64)
	if pct {
		return s + "%"
	}
	return s
}

// CheckRules runs every rule that applies over an output: the results of the broken ones
// (a rule with problems is broken) and of the near ones.
func CheckRules(rules []Rule, o Output) (broken, near []RuleResult) {
	for _, r := range rules {
		if !r.Applies(o.Agent, o.Head) {
			continue
		}
		if len(r.Problems) > 0 {
			broken = append(broken, RuleResult{Rule: r, Broken: true, Why: "the rule can't be checked: " + strings.Join(r.Problems, "; ")})
			continue
		}
		b, n, why := CheckRule(r.Check, o)
		switch {
		case b:
			broken = append(broken, RuleResult{Rule: r, Broken: true, Why: why})
		case n:
			near = append(near, RuleResult{Rule: r, Near: true})
		}
	}
	return broken, near
}

// Blocks says whether any rule blocks an output (LAW-40).
func Blocks(rules []Rule, o Output) bool {
	b, _ := CheckRules(rules, o)
	return len(b) > 0
}

// RulesUp are the rules that apply in the first space of chain (a space, then the spaces
// above it, nearest first), from each space's own rules: every rule of every space in the
// chain, so a team only ever adds to its department's (LAW-24).
func RulesUp(own map[string][]Rule, chain []string) []Rule {
	var out []Rule
	seen := map[string]bool{}
	for _, sp := range chain {
		for _, r := range own[sp] {
			if !seen[r.Doc] {
				seen[r.Doc] = true
				out = append(out, r)
			}
		}
	}
	return out
}

// chainOf is a space and the spaces above it, nearest first, at most 8.
func (x Stewards) chainOf(name string) []string {
	chain := []string{name}
	for p := name; x.Parent != nil && len(chain) < 8; {
		if p = x.Parent(p); p == "" || contains(chain, p) {
			break
		}
		chain = append(chain, p)
	}
	return chain
}

// RulesFor are the rules that apply in space name: its own and those of every space above
// it. They are read by code whoever is asking: a rule binds every agent output in the
// space, so it is never checked as the agent's person.
func (x Stewards) RulesFor(ctx context.Context, name string) ([]Rule, error) {
	chain := x.chainOf(name)
	cand, err := x.candidates(ctx, chain, RecordRule)
	if err != nil {
		return nil, err
	}
	own := map[string][]Rule{}
	for _, rec := range cand {
		r, ok := ParseRule(rec.c.Text)
		if !ok {
			continue
		}
		r.Doc, r.Cite, r.Title, r.Space = rec.key, rec.c.Cite, titleOrID(rec.c), rec.space
		own[rec.space] = append(own[rec.space], r)
	}
	return RulesUp(own, chain), nil
}

// Guard checks an output of agent in space name against its rules before it goes anywhere.
// A broken rule writes an audit row first, tells the rule's owner in their own queue (the
// role's holders, else the space's stewards) and returns ErrRuleBlocked with the rule's
// sentence; near are the rules within 10% of their limit, which pass.
func (x Stewards) Guard(ctx context.Context, name string, o Output) ([]RuleResult, error) {
	rules, err := x.RulesFor(ctx, name)
	if err != nil {
		return nil, err
	}
	broken, near := CheckRules(rules, o)
	if len(broken) == 0 {
		return near, nil
	}
	sum := hashOf(o.Text + "\x00" + strings.Join(o.Recipients, ","))
	for _, b := range broken {
		if _, err := x.Audit.Write(ctx, audit.Event{Actor: "agent:" + o.Agent, Kind: "guardrail", Subject: "rule:" + b.Rule.Doc, State: "rule_blocked",
			PayloadSHA256: sum, Reason: "agent=" + o.Agent, Space: auditSpace(SpaceKey(name))}); err != nil {
			return nil, fmt.Errorf("%w: audit: %v", ErrUnavailable, err)
		}
		if err := x.tellRuleOwner(ctx, name, o.Agent, b); err != nil {
			return nil, err
		}
	}
	b := broken[0]
	sentence := b.Rule.Sentence
	if sentence == "" {
		sentence = b.Rule.Title
	}
	return nil, &RuleBlockedError{Doc: b.Rule.Doc, Sentence: sentence, Why: b.Why}
}

// RuleAsker marks a rule's notice in its owner's queue.
const RuleAsker = "rules"

// RuleBlock marks a rule's notice: which rule, which agent, and what broke it.
type RuleBlock struct {
	Doc   string `json:"doc"`
	Agent string `json:"agent"`
	Why   string `json:"why"`
}

// tellRuleOwner puts "A rule stopped …" in the queue of each of the rule's owners, else of
// the space's stewards: the rule's sentence and what broke it, never the output.
func (x Stewards) tellRuleOwner(ctx context.Context, name, agent string, b RuleResult) error {
	users, err := x.ownerUsers(ctx, b.Rule.Space, b.Rule.Owner)
	if err != nil {
		return err
	}
	keys := []string{}
	for _, u := range users {
		keys = append(keys, PersonKey(u))
	}
	if len(keys) == 0 {
		keys = []string{SpaceKey(name)}
	}
	text := "A rule stopped " + b.Rule.Title + ": " + b.Why
	for _, k := range keys {
		q := StewardQuestion{ID: x.NewID("qs_"), Tenant: x.Agent.Tenant, Asker: RuleAsker, Question: firstLine(text), Space: k, At: x.Now().UTC(),
			Rule: &RuleBlock{Doc: b.Rule.Doc, Agent: agent, Why: b.Why}}
		if err := x.Store.PutStewardQuestion(ctx, q); err != nil {
			return fmt.Errorf("%w: questions: %v", ErrUnavailable, err)
		}
	}
	return nil
}

// RulesResponse is GET /v1/spaces/NAME/rules.
type RulesResponse struct {
	Space  string     `json:"space"`
	Rules  []RuleView `json:"rules"`
	Hidden int        `json:"hidden"`
}

// RuleView is one rule as a member sees it.
type RuleView struct {
	Doc       string   `json:"doc"`
	Cite      string   `json:"cite"`
	Title     string   `json:"title"`
	Space     string   `json:"space"`
	Owner     string   `json:"owner"`
	AppliesTo []string `json:"applies_to"`
	Check     string   `json:"check"`
	Inherited bool     `json:"inherited,omitempty"`
	Problems  []string `json:"problems,omitempty"`
}

// Rules are the rules that apply in space name that the member can open, the rest counted;
// problems only for the rule's owner and the space's stewards.
func (x Stewards) Rules(ctx context.Context, s tenancy.Scope, name string) (RulesResponse, error) {
	if err := x.member(ctx, s, name); err != nil {
		return RulesResponse{}, err
	}
	rules, err := x.RulesFor(ctx, name)
	if err != nil {
		return RulesResponse{}, err
	}
	keys := make([]string, 0, len(rules))
	for _, r := range rules {
		keys = append(keys, r.Doc)
	}
	open := map[string]bool{}
	for _, k := range keys {
		ok, err := x.Agent.openAll(ctx, s, []string{k})
		if err != nil {
			return RulesResponse{}, err
		}
		open[k] = ok
	}
	_, _, notSteward := x.steward(ctx, s, name)
	mine := x.emailSet(ctx, s.User())
	out := RulesResponse{Space: name, Rules: []RuleView{}}
	for _, r := range rules {
		if !open[r.Doc] {
			out.Hidden++
			continue
		}
		v := RuleView{Doc: r.Doc, Cite: r.Cite, Title: r.Title, Space: r.Space, Owner: r.Owner, AppliesTo: r.AppliesTo, Check: r.Check.Raw, Inherited: r.Space != name}
		if notSteward == nil || mine[r.Owner] || x.holdsOwner(ctx, s, r) {
			v.Problems = r.Problems
		}
		out.Rules = append(out.Rules, v)
	}
	sort.SliceStable(out.Rules, func(i, j int) bool { return !out.Rules[i].Inherited && out.Rules[j].Inherited })
	return out, nil
}

// holdsOwner says whether s holds the rule's owner role now.
func (x Stewards) holdsOwner(ctx context.Context, s tenancy.Scope, r Rule) bool {
	if RoleOf(r.Owner) == "" {
		return false
	}
	hs, err := x.holdersOf(ctx, r.Space, r.Owner)
	if err != nil {
		return false
	}
	mine := x.emailSet(ctx, s.User())
	for _, h := range hs {
		if mine[h] {
			return true
		}
	}
	return false
}

// afterFront is a document's text after its front matter's closing line, the title line an
// indexed first chunk opens with included.
func afterFront(text string) string {
	open := strings.Index(text, "---\n")
	if open < 0 || frontMatter(text) == nil {
		return text
	}
	if close := strings.Index(text[open+4:], "\n---"); close >= 0 {
		rest := text[open+4+close+4:]
		return strings.TrimPrefix(rest, "\n")
	}
	return text
}

// RuleBlockedError is a rule's block: which rule, its sentence and what broke it. It is
// ErrRuleBlocked.
type RuleBlockedError struct{ Doc, Sentence, Why string }

func (e *RuleBlockedError) Error() string {
	return ErrRuleBlocked.Error() + ": " + e.Sentence + " (" + e.Why + ")"
}

// Unwrap makes it ErrRuleBlocked.
func (e *RuleBlockedError) Unwrap() error { return ErrRuleBlocked }

// blockedBy is the rule that blocked err, "" for none.
func blockedBy(err error) string {
	var b *RuleBlockedError
	if errors.As(err, &b) {
		return b.Doc
	}
	return ""
}
