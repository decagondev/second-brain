package cli

import (
	"fmt"
	"io/fs"
	"strings"

	"example.com/second-brain/internal/core/explain"
	"example.com/second-brain/internal/errs"
	"example.com/second-brain/manual"
)

// explainPages are the pages whose field tables sb config explain reads: the cell's
// configuration, the tenant manifest and its spaces.
var explainPages = []string{"sb-cell.5.md", "sb-tenant.5.md", "sb-space.5.md"}

// configExplain is sb config explain KEY (sb(1); SB-9602): the key's row from the manual
// built into this release, with an example line when the page has one.
func (e *env) configExplain(args []string) int {
	const name = "sb config explain"
	args = e.localArgs(args)
	if len(args) != 1 || strings.HasPrefix(args[0], "-") {
		return e.fail(name, errs.New(errs.EUSAGE, "usage: sb config explain KEY, such as model.region or retention_days"))
	}
	key := args[0]
	var rows []explain.Row
	for _, p := range explainPages {
		b, err := fs.ReadFile(manual.Pages, p)
		if err != nil {
			return e.fail(name, errs.New(errs.EUNAVAIL, "the manual isn't in this build"))
		}
		rows = append(rows, explain.Rows(p, b)...)
	}
	var found []explain.Row
	for _, r := range rows {
		if r.Key == key {
			found = append(found, r)
		}
	}
	if len(found) == 0 {
		if r, ok := explain.Find(rows, key); ok {
			found = append(found, r)
		}
	}
	if len(found) == 0 {
		keys := make([]string, 0, len(rows))
		for _, r := range rows {
			keys = append(keys, r.Key)
		}
		if s := explain.DidYouMean(key, keys); s != "" {
			return e.fail(name, errs.New(errs.EUSAGE, "no key %q; did you mean %s?", key, s))
		}
		return e.fail(name, errs.New(errs.EUSAGE, "no key %q in sb-cell(5), sb-tenant(5) or sb-space(5)", key))
	}
	if e.g.JSON {
		return e.json(map[string]any{"key": key, "rows": found})
	}
	for _, r := range found {
		page := strings.TrimSuffix(r.Page, ".md")
		if i := strings.LastIndex(page, "."); i >= 0 {
			page = page[:i] + "(" + page[i+1:] + ")"
		}
		fmt.Fprintf(e.out, "%s  (%s)\n", r.Key, page)
		for i, c := range r.Cells {
			if i < len(r.Columns) && r.Columns[i] != "" {
				fmt.Fprintf(e.out, "  %s: %s\n", strings.ToLower(r.Columns[i]), c)
				continue
			}
			fmt.Fprintf(e.out, "  %s\n", c)
		}
		if r.Example != "" {
			fmt.Fprintf(e.out, "  example: %s\n", r.Example)
		}
	}
	return 0
}
