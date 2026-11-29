package extractive

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
)

// recordsFilter turns a records question into a filter from its words alone (SB-7105), as
// the offline model: the first listed type the question names, and for each field a word
// of whose name the question uses, the number or month after over, under, before or after.
func recordsFilter(msg string) string {
	_, q, _ := strings.Cut(msg, "<<question>>\n")
	q, _, _ = strings.Cut(q, "\n<</question>>")
	lq := strings.ToLower(q)
	year, month := "", ""
	if m := todayRe.FindStringSubmatch(msg); m != nil {
		year, month = m[1], m[2]
	}
	type cond struct {
		Field string `json:"field"`
		Op    string `json:"op"`
		Value string `json:"value"`
	}
	for _, m := range typeLineRe.FindAllStringSubmatch(msg, -1) {
		typ := m[1]
		if !strings.Contains(lq, typ) {
			continue
		}
		var where []cond
		for _, f := range strings.Split(m[2], ", ") {
			f = strings.TrimSpace(f)
			for _, w := range strings.Split(f, "_") {
				if len(w) < 4 {
					continue
				}
				stem := w[:4]
				i := strings.Index(lq, stem)
				if i < 0 {
					continue
				}
				rest := lq[i:]
				a, d := amountRe.FindStringSubmatchIndex(rest), monthRe.FindStringSubmatchIndex(rest)
				switch {
				case a != nil && (d == nil || a[2] < d[2]):
					mm := amountRe.FindStringSubmatch(rest)
					where = append(where, cond{Field: f, Op: map[string]string{"over": ">", "above": ">", "more than": ">", "under": "<", "below": "<", "less than": "<"}[mm[1]], Value: number(mm[2], mm[3])})
				case d != nil && year != "":
					mm := monthRe.FindStringSubmatch(rest)
					y := year
					if months[mm[2][:3]] <= month { // a month already this year is next year's
						if n, err := strconv.Atoi(year); err == nil {
							y = strconv.Itoa(n + 1)
						}
					}
					where = append(where, cond{Field: f, Op: map[string]string{"before": "<", "after": ">"}[mm[1]], Value: y + "-" + months[mm[2][:3]] + "-01"})
				}
				break
			}
		}
		var b strings.Builder
		enc := json.NewEncoder(&b)
		enc.SetEscapeHTML(false) // < and > are a filter's operators
		_ = enc.Encode(map[string]any{"type": typ, "where": where})
		return strings.TrimSpace(b.String())
	}
	return `{"type": "", "where": []}`
}

var (
	typeLineRe = regexp.MustCompile(`(?m)^Type ([a-z-]+): (.*)$`)
	todayRe    = regexp.MustCompile(`Today is (\d{4})-(\d{2})-`)
	amountRe   = regexp.MustCompile(`^[a-z_ ]*?\b(over|above|more than|under|below|less than) \$?([0-9][0-9,.]*)\s*(k|m)?\b`)
	monthRe    = regexp.MustCompile(`^[a-z_ ]*?\b(before|after) (jan|feb|mar|apr|may|jun|jul|aug|sep|oct|nov|dec)[a-z]*`)
	months     = map[string]string{"jan": "01", "feb": "02", "mar": "03", "apr": "04", "may": "05", "jun": "06", "jul": "07", "aug": "08", "sep": "09", "oct": "10", "nov": "11", "dec": "12"}
)

// number is "10" with "k" as 10000.
func number(n, unit string) string {
	f, err := strconv.ParseFloat(strings.ReplaceAll(n, ",", ""), 64)
	if err != nil {
		return n
	}
	switch unit {
	case "k":
		f *= 1000
	case "m":
		f *= 1000000
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}
