// Package ledger is the text every read-only ledger adapter writes for a bill, an invoice and
// the books' close date (sb-connector(3), Ledgers; SB-8801), so the finance views read
// QuickBooks and Xero alike.
package ledger

import "strings"

// BillText is a bill's text: one "Name: value" line each.
func BillText(vendor, amount, open, dated, due, account, class string) string {
	lines := []string{"Vendor: " + vendor, "Amount: " + amount, "Open: " + open, "Dated: " + dated, "Due: " + due}
	if account != "" {
		lines = append(lines, "Account: "+account)
	}
	if class != "" {
		lines = append(lines, "Class: "+class)
	}
	return strings.Join(lines, "\n")
}

// InvoiceText is an invoice's text.
func InvoiceText(customer, amount, open, dated, due string) string {
	return strings.Join([]string{"Customer: " + customer, "Amount: " + amount, "Open: " + open, "Dated: " + dated, "Due: " + due}, "\n")
}

// BooksText is the books' close date (YYYY-MM-DD, or "" for never closed).
func BooksText(closed string) string { return "Books closed through: " + closed }
