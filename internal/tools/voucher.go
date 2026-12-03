package tools

import (
	"fmt"
	"strings"
	"time"

	"github.com/mayagurutech/tallyguru/internal/store"
)

// voucherLines shows one voucher with every line: ledger, group, Dr/Cr (item 12 of the
// field report: before this, the only way was a Day Book export to Excel).
// Found by type + number; date (from) when the number repeats.
func (e *Env) voucherLines(db *store.DB, a map[string]any) (string, error) {
	typ, num, date := str(a, "type"), str(a, "number"), str(a, "from")
	if num == "" {
		return "", fmt.Errorf("give the voucher number (and type; the date in from when the number repeats)")
	}
	q := `SELECT guid, date, type, number, party, reference, narration, cancelled FROM vouchers WHERE number = ?`
	args := []any{num}
	if typ != "" {
		q += ` AND lower(type) = lower(?)`
		args = append(args, typ)
	}
	if len(date) == 10 {
		q += ` AND date = ?`
		args = append(args, date)
	}
	rows, err := db.Query(q+` ORDER BY date LIMIT 6`, args...)
	if err != nil {
		return "", err
	}
	type vch struct {
		guid, date, typ, num, party, ref, narr string
		cancelled                              int
	}
	var vs []vch
	for rows.Next() {
		var v vch
		rows.Scan(&v.guid, &v.date, &v.typ, &v.num, &v.party, &v.ref, &v.narr, &v.cancelled)
		vs = append(vs, v)
	}
	rows.Close()
	switch {
	case len(vs) == 0:
		return fmt.Sprintf("No voucher no. %s found in the synced books.", num), nil
	case len(vs) > 1:
		var s []string
		for _, v := range vs {
			s = append(s, v.typ+" "+v.date)
		}
		return fmt.Sprintf("%d vouchers numbered %s (%s): give type and date (from).", len(vs), num, strings.Join(s, "; ")), nil
	}
	v := vs[0]
	type line struct {
		ledger, group string
		amt           int64
	}
	var ls []line
	lr, err := db.Query(`SELECT vl.ledger, COALESCE(l.parent,''), vl.amount FROM vlines vl LEFT JOIN ledgers l ON l.name = vl.ledger
		WHERE vl.voucher_guid = ? ORDER BY vl.seq`, v.guid)
	if err != nil {
		return "", err
	}
	for lr.Next() {
		var x line
		lr.Scan(&x.ledger, &x.group, &x.amt)
		ls = append(ls, x)
	}
	lr.Close() // before show(), which may query
	t, _ := time.Parse(time.DateOnly, v.date)
	var b strings.Builder
	fmt.Fprintf(&b, "%s no. %s, %s", v.typ, v.num, t.Format("02-01-2006"))
	if v.cancelled == 1 {
		b.WriteString(" (CANCELLED)")
	}
	if v.party != "" {
		fmt.Fprintf(&b, "\nParty: %s", e.show(db, v.party, ""))
	}
	if v.ref != "" {
		fmt.Fprintf(&b, " | Ref: %s", v.ref)
	}
	b.WriteString("\nLedger | Group | Dr | Cr")
	var dr, cr int64
	for _, x := range ls {
		d, c := "", ""
		if x.amt < 0 {
			d, dr = amt(-x.amt), dr-x.amt
		} else {
			c, cr = amt(x.amt), cr+x.amt
		}
		fmt.Fprintf(&b, "\n%s | %s | %s | %s", e.show(db, x.ledger, x.group), dash(x.group), d, c)
	}
	fmt.Fprintf(&b, "\nTotal | | %s | %s", amt(dr), amt(cr))
	if v.narr != "" {
		fmt.Fprintf(&b, "\nNarration: %s", v.narr)
	}
	b.WriteString("\nStock-item lines are not kept in the local books.")
	return b.String(), nil
}
