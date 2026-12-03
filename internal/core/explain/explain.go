// Package explain makes a configuration mistake explain itself (sb(1), sb config explain;
// SB-9602): every key's row from the manual, a did-you-mean for a key that isn't one, and
// the line and column of a byte offset.
package explain

import (
	"bufio"
	"bytes"
	"regexp"
	"sort"
	"strings"
)

// Row is one key's row in a manual's field table.
type Row struct {
	Page string `json:"page"` // e.g. sb-cell.5.md
	Key  string `json:"key"`  // e.g. model.region
	// Cells are the row's other columns as the page has them: type, required, default and
	// what it does.
	Cells []string `json:"cells"`
	// Columns are the names of those columns from the table's header, where it has one.
	Columns []string `json:"columns,omitempty"`
	// Example is a line of the page's EXAMPLES that sets the key, if one does.
	Example string `json:"example,omitempty"`
}

var (
	rowRe = regexp.MustCompile("^\\| ((?:`[a-zA-Z_][a-zA-Z0-9_.\\[\\]-]*`(?:, )?)+) \\|(.*)\\|\\s*$")
	keyRe = regexp.MustCompile("`([^`]+)`")
)

// Rows reads every key row of page's tables: a row whose first cell is keys in backquotes,
// one Row a key.
func Rows(page string, src []byte) []Row {
	var out []Row
	var examples []string
	inExamples := false
	var prev string
	var columns []string
	sc := bufio.NewScanner(bytes.NewReader(src))
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "## ") {
			inExamples = strings.TrimSpace(line) == "## EXAMPLES"
		}
		if inExamples {
			examples = append(examples, line)
			continue
		}
		if strings.HasPrefix(line, "|-") || strings.HasPrefix(line, "| -") || strings.HasPrefix(line, "|:") {
			columns = nil
			if hs := strings.Split(strings.Trim(strings.TrimSpace(prev), "|"), "|"); len(hs) > 1 {
				for _, h := range hs[1:] {
					columns = append(columns, strings.TrimSpace(h))
				}
			}
		}
		prev = line
		m := rowRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		var cells []string
		for _, c := range strings.Split(m[2], " | ") {
			cells = append(cells, strings.TrimSpace(c))
		}
		for _, k := range keyRe.FindAllStringSubmatch(m[1], -1) {
			r := Row{Page: page, Key: k[1], Cells: cells}
			if len(columns) == len(cells) {
				r.Columns = columns
			}
			out = append(out, r)
		}
	}
	for i := range out {
		leaf := out[i].Key
		if j := strings.LastIndex(leaf, "."); j >= 0 {
			leaf = leaf[j+1:]
		}
		for _, l := range examples {
			t := strings.TrimSpace(l)
			if strings.HasPrefix(t, leaf+":") || strings.HasPrefix(t, `"`+leaf+`":`) {
				out[i].Example = t
				break
			}
		}
	}
	return out
}

// Find is the row for key among rows: exactly, or the one whose key ends in "."+key.
func Find(rows []Row, key string) (Row, bool) {
	var tail []Row
	for _, r := range rows {
		if r.Key == key {
			return r, true
		}
		if strings.HasSuffix(r.Key, "."+key) {
			tail = append(tail, r)
		}
	}
	if len(tail) == 1 {
		return tail[0], true
	}
	return Row{}, false
}

// DidYouMean is the known key closest to word, if one is within two edits (or differs only
// by its separators); "" if none is.
func DidYouMean(word string, known []string) string {
	best, bestD := "", 3
	norm := func(s string) string {
		return strings.NewReplacer("_", "", "-", "", ".", "").Replace(strings.ToLower(s))
	}
	sorted := append([]string(nil), known...)
	sort.Strings(sorted)
	for _, k := range sorted {
		if k == word {
			return ""
		}
		d := distance(word, k)
		if norm(word) == norm(k) {
			d = 0
		}
		if d < bestD {
			best, bestD = k, d
		}
	}
	return best
}

// distance is the Levenshtein distance between a and b.
func distance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	cur := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev, cur = cur, prev
	}
	return prev[len(rb)]
}

// Position is the 1-based line and column of byte offset in src.
func Position(src []byte, offset int64) (line, col int) {
	if offset > int64(len(src)) {
		offset = int64(len(src))
	}
	if offset < 0 {
		offset = 0
	}
	before := src[:offset]
	line = bytes.Count(before, []byte("\n")) + 1
	col = int(offset) - (bytes.LastIndexByte(before, '\n') + 1) + 1
	return line, col
}
