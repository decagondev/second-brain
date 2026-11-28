package wire

import (
	"context"

	"example.com/second-brain/internal/core/ports"
	"example.com/second-brain/internal/core/prompts"
)

// How chunks are indexed (SB-6303, SB-6304): each chunk has a header naming where it sits
// and is stemmed in its language; with sb-cell(5) ingest.context: model, the small tier also
// writes one line per document version on what it is about, for every chunk's header. The
// index records its format, and a cell whose format changed rebuilds the index as it does
// for a new embedder (sb-ingest(7)).

// IndexFormats name how chunks are indexed.
const (
	IndexFormatHeader = "header1"
	IndexFormatAbout  = "header1+about"
)

// IndexFormat is how this cell indexes chunks.
func (c *Cell) IndexFormat() string {
	if c.Config.Ingest.Context == "model" {
		return IndexFormatAbout
	}
	return IndexFormatHeader
}

// about is the ingest pipeline's About: nil unless ingest.context is model. It goes to the
// small tier (the main one while the evals job holds the small tier, LAW-06), through the
// gateway, so it keeps the region and counts in the month's spend.
func (c *Cell) about() func(ctx context.Context, title, text string) (string, error) {
	if c.Config.Ingest.Context != "model" {
		return nil
	}
	return func(ctx context.Context, title, text string) (string, error) {
		a := c.Parts().Agent
		m := a.Model
		if a.Small != nil && a.SmallHeld != nil && !a.SmallHeld() {
			m = a.Small
		}
		if m == nil {
			return "", nil
		}
		pr, err := prompts.Get("about")
		if err != nil {
			return "", err
		}
		resp, err := m.Complete(ctx, ports.ModelRequest{System: pr.Text, MaxTokens: 80,
			Messages: []ports.Message{{Role: "user", Content: "<<document title=\"" + sanitizeAttr(title) + "\">>\n" + text + "\n<</document>>"}}})
		if err != nil {
			return "", err
		}
		return resp.Text, nil
	}
}

// sanitizeAttr keeps a title from closing its data block's attribute.
func sanitizeAttr(s string) string {
	out := make([]rune, 0, len(s))
	for _, r := range s {
		if r == '"' || r == '<' || r == '>' || r == '\n' {
			r = ' '
		}
		out = append(out, r)
	}
	return string(out)
}
