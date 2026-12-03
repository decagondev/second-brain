package laws

import (
	"context"
	"fmt"
	"math/rand"
	"strings"

	"example.com/second-brain/examples/local"
	"example.com/second-brain/internal/core/ask"
	"example.com/second-brain/internal/core/helpdocs"
	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/report"
	"example.com/second-brain/internal/core/sampledocs"
	"example.com/second-brain/manual"
)

// LAW-50 Samples and help stay labelled and apart (SB-9406, SB-9503; sb-laws(7)). Random
// traces asked in company spaces, the help space and the sample space through the real
// counts: no ask in a space kept apart is counted in adoption, usage by space or an agent's
// value. Random sources through the help and sample spaces' connectors: each allows its own
// documents and nothing else, so a company document can never enter a help answer, and the help space's
// pages for members never include an operator's page.

// Apartness is the system under test.
type Apartness struct {
	Counted func(t ask.Trace) bool
	Askers  func(ts []ask.Trace) int
	BySpace func(ts []ask.Trace) map[string]int
	HelpACL func(refs []ports.SourceRef) []ports.Verdict
	// SampleACL is the sample space's connector (SB-9503), and SampleChunks its chunks.
	SampleACL    func(refs []ports.SourceRef) []ports.Verdict
	SampleChunks func() []ports.Chunk
	// MemberChunks are the help space's chunks for people without the operator role.
	MemberChunks func(pages []helpdocs.Page) []ports.Chunk
}

// RealApartness is the real one.
var RealApartness = Apartness{
	Counted: ask.Counted,
	Askers:  func(ts []ask.Trace) int { return report.AdoptionOf(ts, nil, 100).Asked },
	BySpace: func(ts []ask.Trace) map[string]int {
		out := map[string]int{}
		for _, row := range ask.UsageBySpace(ts, nil) {
			if row.Asks != nil {
				out[row.Space] = *row.Asks
			}
		}
		return out
	},
	HelpACL: func(refs []ports.SourceRef) []ports.Verdict {
		vs, _ := helpdocs.Connector{}.ACL(context.Background(), ports.UserRef{ID: "u"}, refs)
		return vs
	},
	MemberChunks: func(pages []helpdocs.Page) []ports.Chunk {
		return helpdocs.Chunks(pages, helpdocs.Member, "t1", "rel_1")
	},
	SampleACL: func(refs []ports.SourceRef) []ports.Verdict {
		vs, _ := sampledocs.Connector{}.ACL(context.Background(), ports.UserRef{ID: "u"}, refs)
		return vs
	},
	SampleChunks: func() []ports.Chunk {
		docs, err := sampledocs.Docs(local.Share, "share")
		if err != nil {
			return nil
		}
		return sampledocs.Chunks(docs, "t1", "rel_1")
	},
}

var law50Spaces = []string{"spc_help", "help", "spc_sample", "sample", "company", "", "spc_ops", "spc_finance"}

// operatorPages are pages only operators read: runbooks for the cell itself.
var operatorPages = map[string]bool{"sb-cell.5": true, "sb-selfhost.7": true, "sb-admin.3": true, "sb-kill.1": true, "sb-tenant.5": true,
	"sb-models.7": true, "sb-observability.7": true, "sb-onboarding.7": true, "sb-runtime.7": true}

func law50(r *rand.Rand, d Apartness) error {
	var ts []ask.Trace
	company := map[string]bool{}
	for i := 0; i < 1+r.Intn(12); i++ {
		sp := law50Spaces[r.Intn(len(law50Spaces))]
		u := fmt.Sprintf("u%d", r.Intn(6))
		ts = append(ts, ask.Trace{ID: fmt.Sprintf("tr_%d", i), User: u, Space: sp})
		if !ask.Apart(sp) {
			company[u] = true
		}
	}
	for _, t := range ts {
		if d.Counted(t) && ask.Apart(t.Space) {
			return fmt.Errorf("an ask in %q counted as an ask about the company", t.Space)
		}
	}
	if n := d.Askers(ts); n != len(company) {
		return fmt.Errorf("adoption counts %d askers, the company spaces have %d", n, len(company))
	}
	for sp := range d.BySpace(ts) {
		if ask.Apart(sp) {
			return fmt.Errorf("usage by space has a row for %s", sp)
		}
	}

	kinds := []string{"help", "sample", "docs", "chat", "tickets", "folder"}
	ids := []string{"sb-ask.3", "sb-cell.5", "handbook.md", "C123", "sb", "x/sb-ask.3", "operations/depot-hours.md"}
	var refs []ports.SourceRef
	for i := 0; i < 1+r.Intn(8); i++ {
		refs = append(refs, ports.SourceRef{Kind: kinds[r.Intn(len(kinds))], ID: ids[r.Intn(len(ids))]})
	}
	vs := d.HelpACL(refs)
	if len(vs) != len(refs) {
		return fmt.Errorf("the help connector answered %d verdicts for %d sources", len(vs), len(refs))
	}
	for i, ref := range refs {
		if vs[i] == ports.VerdictAllow && ref.Kind != helpdocs.Kind {
			return fmt.Errorf("the help space allowed %s:%s, which isn't a help page", ref.Kind, ref.ID)
		}
	}
	vs = d.SampleACL(refs)
	if len(vs) != len(refs) {
		return fmt.Errorf("the sample connector answered %d verdicts for %d sources", len(vs), len(refs))
	}
	for i, ref := range refs {
		if vs[i] == ports.VerdictAllow && ref.Kind != sampledocs.Kind {
			return fmt.Errorf("the sample space allowed %s:%s, which isn't a sample document", ref.Kind, ref.ID)
		}
	}
	sample := d.SampleChunks()
	if len(sample) == 0 {
		return fmt.Errorf("the sample space has no chunks")
	}
	for _, c := range []ports.Chunk{sample[r.Intn(len(sample))], sample[r.Intn(len(sample))]} {
		if c.Kind != sampledocs.Kind || !strings.HasPrefix(c.Title, sampledocs.Prefix) {
			return fmt.Errorf("a sample chunk %s:%s isn't labelled Sample", c.Kind, c.SourceID)
		}
	}

	pages, err := helpdocs.Pages(manual.Pages)
	if err != nil {
		return err
	}
	var some []helpdocs.Page
	for _, p := range pages {
		if r.Intn(3) == 0 || operatorPages[p.Name] {
			some = append(some, p)
		}
	}
	for _, c := range d.MemberChunks(some) {
		if operatorPages[c.SourceID] || c.Kind != helpdocs.Kind {
			return fmt.Errorf("the members' help space holds %s:%s, an operator's page", c.Kind, c.SourceID)
		}
	}
	return nil
}
