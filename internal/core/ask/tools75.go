package ask

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"example.com/second-brain/internal/core/argcheck"
	"example.com/second-brain/internal/core/manifest"
)

// Where the work is (sb-agents(7), The first things agents may do; SB-7603 to SB-7606): the
// CRM, the support desk, documents and the code host. Each tool is an adapter against its
// vendor, a recorded fake until a real account proves it, and runs on the tool bus as the
// agent's person. Code checks each act's own limits before it is kept: a CRM field the space
// allows and never an amount, a stage, an owner or a price; a new document only in the space's
// drafts folder; and a draft pull request only on a new agent/ branch, never a merge.

// The limits the code checks of these tools.
var (
	// draftBranchRe is the only branch a draft pull request may be opened on.
	draftBranchRe = regexp.MustCompile(`^agent/[a-z0-9][a-z0-9._-]{0,60}$`)
	// codeOps are what a code-host act may never do, by its fields' op.
	codeOps = map[string]bool{"merge": true, "ready": true, "push": true, "settings": true, "ci": true, "delete-branch": true}
)

// toolChecks are a tool's own limits, by code (SB-7603 to SB-7606).
func (x Stewards) toolChecks(a *AgentAct, p ActPayload) error {
	if t, _ := ToolOf(a.Tool); t.Declared { // SB-7607: only as declared (LAW-42)
		var raw struct {
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(a.Payload, &raw); err != nil || len(raw.Arguments) == 0 {
			return fmt.Errorf("%w: a declared tool's payload holds its arguments", ErrInvalid)
		}
		if err := argcheck.Check(t.Schema, raw.Arguments); err != nil {
			return fmt.Errorf("%w: %v", ErrInvalid, err)
		}
		a.Checks = append(a.Checks, "schema")
		return nil
	}
	switch a.Tool {
	case "crm-field":
		if len(p.Fields) == 0 {
			return fmt.Errorf("%w: crm-field takes fields", ErrInvalid)
		}
		allowed := []string{}
		if x.CRMFields != nil {
			allowed = x.CRMFields(a.Space)
		}
		names := make([]string, 0, len(p.Fields))
		for k := range p.Fields {
			names = append(names, k)
		}
		sort.Strings(names)
		for _, k := range names {
			if manifest.NeverCRMField(k) {
				return fmt.Errorf("%w: %s is never written by an agent", ErrNeverGranted, k)
			}
			if !contains(allowed, k) {
				return fmt.Errorf("%w: %s isn't one of the space's crm_fields", ErrNotInRegistry, k)
			}
		}
		a.Checks = append(a.Checks, "crm_fields")
	case "doc-draft":
		folder := ""
		if x.DraftsFolder != nil {
			folder = x.DraftsFolder(a.Space)
		}
		if folder == "" || !strings.HasPrefix(a.Target, folder) || strings.Contains(a.Target, "..") || strings.HasSuffix(a.Target, "/") {
			return fmt.Errorf("%w: a document is drafted only in the space's drafts folder", ErrNotInRegistry)
		}
		a.Checks = append(a.Checks, "drafts_folder")
	case "draft-pr":
		if !draftBranchRe.MatchString(p.Fields["branch"]) {
			return fmt.Errorf("%w: a draft pull request is opened only on a new agent/ branch", ErrInvalid)
		}
		fallthrough
	case "issue-comment", "issue-label":
		if codeOps[strings.ToLower(p.Fields["op"])] {
			return fmt.Errorf("%w: an agent never merges, pushes, marks ready or changes settings", ErrNotInRegistry)
		}
		a.Checks = append(a.Checks, "code_host")
	}
	return nil
}
