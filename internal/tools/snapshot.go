package tools

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/mayagurutech/tallyguru/internal/mask"
	"github.com/mayagurutech/tallyguru/internal/report"
	"github.com/mayagurutech/tallyguru/internal/store"
)

// Banker snapshot (replaces the Phase 7 module, author 18 Nov 2026): one Excel file with
// financials, ratios, cash flow and working-capital totals. No personal data: every ledger
// name (a party, a lender, a director) is replaced by its group, and PAN/phone/bank numbers
// are masked. Group names, the company name and amounts stay.

type snapSheet struct {
	Name string
	Rows [][]string
}

func (e *Env) snapshotSheets(db *store.DB, p report.Period) ([]snapSheet, error) {
	bk, err := report.Load(db.DB, db.Label.Company, p)
	if err != nil {
		return nil, err
	}
	st, err := report.LoadStart(db.DB, db.Label.Company, p)
	if err != nil {
		return nil, err
	}
	privacy := e.Cfg.PrivacyMode // the text renderers must not swap names for codes here
	e.Cfg.PrivacyMode = false
	defer func() { e.Cfg.PrivacyMode = privacy }()
	render := func(f func(*strings.Builder)) [][]string {
		var b strings.Builder
		f(&b)
		var rows [][]string
		for _, ln := range strings.Split(strings.TrimRight(b.String(), "\n"), "\n") {
			rows = append(rows, strings.Split(ln, " | "))
		}
		return rows
	}
	sheets := []snapSheet{
		{"Balance Sheet", render(func(b *strings.Builder) { e.s3BS(b, bk) })},
		{"Profit and Loss", render(func(b *strings.Builder) { e.s3PL(b, bk) })},
		{"Ratios", render(func(b *strings.Builder) { e.ratios(b, bk) })},
		{"Cash Flow", render(func(b *strings.Builder) { e.cashFlow(b, bk, st) })},
	}
	// Working capital: ageing totals only, never parties.
	end, _ := time.Parse("02-01-2006", p.End())
	wc := [][]string{{"Working capital as on " + p.End()}, append([]string{"Days"}, bucketLabels()...)}
	wc[1] = append(wc[1], "Total", "Parties")
	for _, k := range []struct {
		title, group string
		sign         int64
	}{{"Receivables", "Sundry Debtors", -1}, {"Payables", "Sundry Creditors", 1}} {
		r, err := report.AgeParties(db.DB, k.group, k.sign, end)
		if err != nil {
			return nil, err
		}
		row := []string{k.title}
		for _, v := range r.By {
			row = append(row, amt(v))
		}
		row = append(row, amt(r.Total), fmt.Sprint(len(r.Parties)))
		wc = append(wc, row)
		if r.Advances != 0 {
			wc = append(wc, []string{k.title + ": advances (opposite side)", amt(r.Advances), fmt.Sprintf("%d parties", r.NAdv)})
		}
	}
	if o, c, known := bk.Stock(); known {
		wc = append(wc, []string{"Closing stock", amt(c)}, []string{"Opening stock", amt(o)})
	} else {
		wc = append(wc, []string{"Closing stock", "not in the books for this period"})
	}
	sheets = append(sheets, snapSheet{"Working Capital", wc})
	red, err := newRedactor(db)
	if err != nil {
		return nil, err
	}
	for i := range sheets {
		for j, row := range sheets[i].Rows {
			for k, c := range row {
				sheets[i].Rows[j][k] = red.clean(c)
			}
		}
	}
	return sheets, nil
}

func bucketLabels() []string {
	var out []string
	for _, b := range report.Buckets {
		out = append(out, b.Label)
	}
	return out
}

// redactor replaces ledger names with their group (longest names first, so "Ram Traders Pvt"
// goes before "Ram Traders"), skipping names that are also group names or too short to be safe.
type redactor struct {
	names  []string
	parent map[string]string
}

func newRedactor(db *store.DB) (*redactor, error) {
	groups := map[string]bool{}
	rows, err := db.Query(`SELECT name FROM groups`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var g string
		rows.Scan(&g)
		groups[strings.ToLower(g)] = true
	}
	rows.Close()
	r := &redactor{parent: map[string]string{}}
	rows, err = db.Query(`SELECT name, parent FROM ledgers`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var n, p string
		rows.Scan(&n, &p)
		if len(n) < 3 || groups[strings.ToLower(n)] || generic[strings.ToLower(n)] {
			continue
		}
		r.names = append(r.names, n)
		r.parent[strings.ToLower(n)] = p
	}
	sort.Slice(r.names, func(i, j int) bool { return len(r.names[i]) > len(r.names[j]) })
	return r, rows.Err()
}

// generic ledger names that are line items, not people or businesses.
var generic = map[string]bool{"cash": true, "profit & loss a/c": true, "sales": true, "purchase": true}

func (r *redactor) clean(s string) string {
	low := strings.ToLower(s)
	for _, n := range r.names {
		ln := strings.ToLower(n)
		if i := strings.Index(low, ln); i >= 0 {
			// Only whole words: "Rent" must not hit "Current".
			if (i > 0 && isLetter(low[i-1])) || (i+len(ln) < len(low) && isLetter(low[i+len(ln)])) {
				continue
			}
			s = s[:i] + "[" + r.parent[ln] + "]" + s[i+len(ln):]
			low = strings.ToLower(s)
		}
	}
	return mask.Text(s)
}

func isLetter(c byte) bool { return c >= 'a' && c <= 'z' || c >= '0' && c <= '9' }

func (e *Env) snapshot(db *store.DB, p report.Period) (string, error) {
	sheets, err := e.snapshotSheets(db, p)
	if err != nil {
		return "", err
	}
	w, path, err := e.newBook(db.Label.Company, "Banker snapshot "+p.Label())
	if err != nil {
		return "", err
	}
	for _, s := range sheets {
		if err := w.Sheet(s.Name); err != nil {
			return "", err
		}
		for _, row := range s.Rows {
			cells := make([]any, len(row))
			for i, c := range row {
				cells[i] = c
			}
			w.Row(cells...)
		}
	}
	w.Sheet("Note", "Note")
	w.Row("Prepared from the books in Tally with Tally MCP by Guru. Figures are as recorded in the books; not audited unless stated.")
	w.Row("No party, lender or person names: ledger names are shown as their group in [brackets]; PAN, phone and bank numbers are masked.")
	if err := w.Close(); err != nil {
		return "", err
	}
	return fmt.Sprintf("Banker snapshot for %s, %s (balance sheet and P&L in Schedule III layout, ratios, cash flow, working capital; no personal data) saved to:\n%s",
		db.Label.Company, p.Label(), path), nil
}
