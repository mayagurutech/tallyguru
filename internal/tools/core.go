// Package tools holds the MCP tools. The server does the maths; tools return short text
// tables (top N by default), never raw rows.
package tools

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/mayagurutech/tallyguru/internal/auth"
	"github.com/mayagurutech/tallyguru/internal/config"
	"github.com/mayagurutech/tallyguru/internal/crypt"
	"github.com/mayagurutech/tallyguru/internal/mcp"
	"github.com/mayagurutech/tallyguru/internal/store"
	"github.com/mayagurutech/tallyguru/internal/tbcheck"
)

// Env is what tools need.
type Env struct {
	Root string
	Cfg  config.Config
	Box  *crypt.Box
	Now  func() time.Time
}

const companyProp = `"company":{"type":"string","description":"Company name (optional if only one)"}`

func schema(props ...string) json.RawMessage {
	return json.RawMessage(`{"type":"object","properties":{` + strings.Join(append([]string{companyProp}, props...), ",") + `}}`)
}

// Core returns the Phase 1 core tools.
func Core(e *Env) []mcp.Tool {
	return []mcp.Tool{
		{Name: "company_list", Description: "List synced companies with source, last sync and check status.",
			InputSchema: json.RawMessage(`{"type":"object","properties":{}}`), Handler: e.companyList},
		{Name: "sync_status", Description: "Sync and trial-balance check status for a company.",
			InputSchema: schema(), Handler: e.syncStatus},
		{Name: "trial_balance", Description: "Trial balance by group (Dr/Cr), matched with Tally.",
			InputSchema: schema(`"group":{"type":"string","description":"Show ledgers of this group"}`, `"top":{"type":"integer"}`), Handler: e.trialBalance},
		{Name: "ledger_balance", Description: "One ledger: opening, debits, credits, closing, month-wise movement.",
			InputSchema: json.RawMessage(`{"type":"object","properties":{` + companyProp + `,"ledger":{"type":"string"}},"required":["ledger"]}`), Handler: e.ledgerBalance},
		{Name: "outstanding_summary", Description: "Receivables or payables: total and top parties.",
			InputSchema: schema(`"kind":{"type":"string","enum":["receivable","payable"]}`, `"top":{"type":"integer"}`), Handler: e.outstanding},
		{Name: "month_summary", Description: "Month-wise sales, purchases, expenses, GST, receipts, payments.",
			InputSchema: schema(`"months":{"type":"integer","description":"Last N months (default 12)"}`), Handler: e.monthSummary},
	}
}

func str(a map[string]any, k string) string {
	s, _ := a[k].(string)
	return strings.TrimSpace(s)
}

func (e *Env) top(a map[string]any) int {
	if f, ok := a["top"].(float64); ok && f >= 1 {
		return min(int(f), 100)
	}
	return e.Cfg.TopN
}

// open picks the company, then enforces: dev guard, authorisation for this FY, and
// (if checked) a trial balance matching Tally.
func (e *Env) open(a map[string]any, needTB bool) (*store.DB, error) {
	ls, err := store.List(e.Root)
	if err != nil {
		return nil, err
	}
	if len(ls) == 0 {
		return nil, fmt.Errorf("no company synced yet; run: tallyguru sync \"<company>\"")
	}
	want := strings.ToLower(str(a, "company"))
	var hits []store.Label
	for _, l := range ls {
		n := strings.ToLower(l.Company)
		if want == "" || n == want {
			hits = append(hits, l)
		}
	}
	if len(hits) == 0 && want != "" {
		for _, l := range ls {
			if strings.Contains(strings.ToLower(l.Company), want) {
				hits = append(hits, l)
			}
		}
	}
	if len(hits) != 1 {
		var names []string
		for _, l := range ls {
			names = append(names, fmt.Sprintf("%s (%s)", l.Company, l.Source))
		}
		return nil, fmt.Errorf("say which company: %s", strings.Join(names, "; "))
	}
	l := hits[0]
	if err := config.CheckCompany(l.Company); err != nil {
		return nil, err
	}
	if _, err := (auth.Store{Dir: l.Dir(e.Root), Box: e.Box}).Valid(l.Company, e.Now()); err != nil {
		return nil, err
	}
	db, err := store.Open(e.Root, l)
	if err != nil {
		return nil, err
	}
	if needTB {
		if err := tbcheck.Gate(db); err != nil {
			db.Close()
			return nil, err
		}
	}
	return db, nil
}

func (e *Env) companyList(map[string]any) (string, error) {
	ls, err := store.List(e.Root)
	if err != nil || len(ls) == 0 {
		return "No company synced yet.", err
	}
	var b strings.Builder
	b.WriteString("Company | Source | GSTIN | Last sync | TB check\n")
	for _, l := range ls {
		db, err := store.Open(e.Root, l)
		if err != nil {
			fmt.Fprintf(&b, "%s | %s | %s | error: %v\n", l.Company, l.Source, dash(l.GSTIN), err)
			continue
		}
		ls, _ := db.Meta("last_sync")
		tb, _ := db.Meta("tb_status")
		db.Close()
		fmt.Fprintf(&b, "%s | %s | %s | %s | %s\n", l.Company, l.Source, dash(l.GSTIN), when(ls), dash(tb))
	}
	return b.String(), nil
}

func (e *Env) syncStatus(a map[string]any) (string, error) {
	db, err := e.open(a, false)
	if err != nil {
		return "", err
	}
	defer db.Close()
	var n, nl int
	var from, to string
	db.QueryRow(`SELECT COUNT(*), COALESCE(MIN(date),''), COALESCE(MAX(date),'') FROM vouchers`).Scan(&n, &from, &to)
	db.QueryRow(`SELECT COUNT(*) FROM ledgers`).Scan(&nl)
	last, _ := db.Meta("last_sync")
	tb, _ := db.Meta("tb_status")
	rec, _ := (auth.Store{Dir: db.Label.Dir(e.Root), Box: e.Box}).Valid(db.Label.Company, e.Now())
	s := fmt.Sprintf("%s (%s)\nLast sync: %s\nVouchers: %d (%s to %s), ledgers: %d\nTrial balance vs Tally: %s\nAuthorisation: %s FY %s",
		db.Label.Company, db.Label.Source, when(last), n, dash(from), dash(to), nl, dash(tb), rec.Kind, rec.FY)
	if tb != "ok" {
		d, _ := db.Meta("tb_detail")
		s += "\n" + d
	}
	return s, nil
}

// closings: computed closing per ledger = opening + lines (optional vouchers excluded).
const closingsSQL = `SELECT l.name, l.parent, l.opening + COALESCE(m.t,0) bal FROM ledgers l
 LEFT JOIN (SELECT vl.ledger, SUM(vl.amount) t FROM vlines vl JOIN vouchers v ON v.guid=vl.voucher_guid
            WHERE v.optional=0 GROUP BY vl.ledger) m ON m.ledger=l.name`

func (e *Env) trialBalance(a map[string]any) (string, error) {
	db, err := e.open(a, true)
	if err != nil {
		return "", err
	}
	defer db.Close()
	var b strings.Builder
	var dr, cr int64
	if g := str(a, "group"); g != "" {
		list, err := nameBals(db, `SELECT name, bal FROM (`+closingsSQL+`) WHERE parent = ? COLLATE NOCASE AND bal<>0 ORDER BY ABS(bal) DESC`, g)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&b, "%s, group %q (top %d)\nLedger | Balance\n", db.Label.Company, g, e.top(a))
		i, more := 0, 0
		for _, r := range list {
			n, v := r.name, r.bal
			if v < 0 {
				dr -= v
			} else {
				cr += v
			}
			if i++; i <= e.top(a) {
				b.WriteString(e.show(db, n, g) + " | " + side(v) + "\n")
			} else {
				more++
			}
		}
		if i == 0 {
			return fmt.Sprintf("No ledgers with a balance in group %q.", g), nil
		}
		if more > 0 {
			fmt.Fprintf(&b, "(%d more ledgers)\n", more)
		}
		fmt.Fprintf(&b, "Group total | %s | %s\n", amt(dr), amt(cr))
		return b.String(), nil
	}
	rows, err := db.Query(`SELECT parent, SUM(CASE WHEN bal<0 THEN -bal ELSE 0 END), SUM(CASE WHEN bal>0 THEN bal ELSE 0 END), COUNT(*)
		FROM (` + closingsSQL + `) WHERE bal<>0 GROUP BY parent ORDER BY parent`)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	fmt.Fprintf(&b, "%s trial balance (matched with Tally)\nGroup | Ledgers | Dr | Cr\n", db.Label.Company)
	for rows.Next() {
		var g string
		var d, c int64
		var n int
		rows.Scan(&g, &d, &c, &n)
		if g == "" {
			g = "(primary)"
		}
		dr, cr = dr+d, cr+c
		fmt.Fprintf(&b, "%s | %d | %s | %s\n", g, n, amt(d), amt(c))
	}
	fmt.Fprintf(&b, "Total | | %s | %s\n", amt(dr), amt(cr))
	return b.String(), nil
}

func (e *Env) ledgerBalance(a map[string]any) (string, error) {
	q := str(a, "ledger")
	if q == "" {
		return "", fmt.Errorf("give a ledger name")
	}
	db, err := e.open(a, true)
	if err != nil {
		return "", err
	}
	defer db.Close()
	if real := db.PartyName(q); real != "" { // privacy-mode code such as P001
		q = real
	}
	var name, parent string
	var opening int64
	err = db.QueryRow(`SELECT name, parent, opening FROM ledgers WHERE name = ? COLLATE NOCASE`, q).Scan(&name, &parent, &opening)
	if err != nil {
		rows, _ := db.Query(`SELECT name, parent FROM ledgers WHERE name LIKE ? ORDER BY name LIMIT 6`, "%"+q+"%")
		var c, parents, shown []string
		for rows.Next() {
			var n, p string
			rows.Scan(&n, &p)
			c, parents = append(c, n), append(parents, p)
		}
		rows.Close() // close before show(): it may query the DB
		for i := range c {
			shown = append(shown, e.show(db, c[i], parents[i]))
		}
		if len(c) > 1 {
			c = shown
		}
		switch len(c) {
		case 0:
			return "", fmt.Errorf("no ledger matching %q", q)
		case 1:
			a["ledger"] = c[0]
			db.Close()
			return e.ledgerBalance(a)
		default:
			return "", fmt.Errorf("several ledgers match %q: %s", q, strings.Join(c, "; "))
		}
	}
	shownName := e.show(db, name, parent) // before opening a cursor (single DB connection)
	rows, err := db.Query(`SELECT substr(v.date,1,7), SUM(CASE WHEN vl.amount<0 THEN -vl.amount ELSE 0 END),
		SUM(CASE WHEN vl.amount>0 THEN vl.amount ELSE 0 END), COUNT(*)
		FROM vlines vl JOIN vouchers v ON v.guid=vl.voucher_guid
		WHERE vl.ledger=? AND v.optional=0 GROUP BY 1 ORDER BY 1`, name)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	var b strings.Builder
	fmt.Fprintf(&b, "%s (under %s)\nOpening: %s\nMonth | Entries | Dr | Cr\n", shownName, dash(parent), side(opening))
	var dr, cr int64
	bal := opening
	n := 0
	for rows.Next() {
		var m string
		var d, c int64
		var k int
		rows.Scan(&m, &d, &c, &k)
		dr, cr, n = dr+d, cr+c, n+k
		bal += c - d
		t, _ := time.Parse("2006-01", m)
		fmt.Fprintf(&b, "%s | %d | %s | %s\n", t.Format("Jan 2006"), k, amt(d), amt(c))
	}
	fmt.Fprintf(&b, "Total | %d | %s | %s\nClosing: %s", n, amt(dr), amt(cr), side(bal))
	return b.String(), nil
}

func (e *Env) outstanding(a map[string]any) (string, error) {
	db, err := e.open(a, true)
	if err != nil {
		return "", err
	}
	defer db.Close()
	group, title, sign := "Sundry Debtors", "Receivables", int64(-1) // debtors normally Dr
	if str(a, "kind") == "payable" {
		group, title, sign = "Sundry Creditors", "Payables", 1
	}
	// Includes ledgers in sub-groups of Sundry Debtors/Creditors.
	list, err := nameBals(db, `SELECT name, bal FROM (`+closingsSQL+`)
		WHERE (parent = ?1 OR parent IN (SELECT name FROM group_anc WHERE ancestor = ?1))
		AND bal<>0 ORDER BY bal*?2 DESC`, group, sign)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	var total, adv int64
	var n, nadv int
	var lines []string
	for _, r := range list {
		p, v := r.name, r.bal
		if v*sign > 0 {
			total += v * sign
			n++
			if len(lines) < e.top(a) {
				lines = append(lines, fmt.Sprintf("%s | %s", e.show(db, p, group), amt(v*sign)))
			}
		} else {
			adv += -v * sign
			nadv++
		}
	}
	fmt.Fprintf(&b, "%s, %s (%s): %s from %s\n", db.Label.Company, title, group, amt(total), parties(n))
	if n > 0 {
		fmt.Fprintf(&b, "Top %d:\nParty | Amount\n%s\n", len(lines), strings.Join(lines, "\n"))
	}
	if nadv > 0 {
		fmt.Fprintf(&b, "Opposite balances (advances): %s from %s\n", amt(adv), parties(nadv))
	}
	b.WriteString("Note: balances only; bill-wise ageing comes with Reports.")
	return b.String(), nil
}

func dash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func when(rfc string) string {
	t, err := time.Parse(time.RFC3339, rfc)
	if err != nil {
		return "never"
	}
	return t.Format("02-01-2006 15:04")
}

// amt formats positive paise as Indian rupees without side.
func amt(p int64) string {
	s := tbcheck.Rs(p)
	return strings.TrimSuffix(strings.TrimSuffix(s, " Cr"), " Dr")
}

// side shows a Tally-signed balance as "x Dr" / "x Cr"; columns use amt.
func side(p int64) string {
	if p == 0 {
		return "0.00"
	}
	return tbcheck.Rs(p)
}

func parties(n int) string {
	if n == 1 {
		return "1 party"
	}
	return fmt.Sprintf("%d parties", n)
}

// partyGroups hold ledgers whose names are personal/business identities.
var partyGroups = map[string]bool{"Sundry Debtors": true, "Sundry Creditors": true}

// show returns the name to send to the AI: a stable code in privacy mode for parties.
func (e *Env) show(db *store.DB, name, parent string) string {
	if !e.Cfg.PrivacyMode {
		return name
	}
	if !partyGroups[canonGroup(parent)] {
		// Sub-groups under debtors/creditors are parties too.
		var n int
		db.QueryRow(`SELECT COUNT(*) FROM group_anc WHERE name = ? COLLATE NOCASE
			AND ancestor IN ('Sundry Debtors','Sundry Creditors')`, parent).Scan(&n)
		if n == 0 {
			return name
		}
	}
	if c, err := db.PartyCode(name); err == nil {
		return c
	}
	return "(party)" // never fall back to the real name
}

// canonGroup matches group names case-insensitively ("sundry debtors" typed by the AI).
func canonGroup(g string) string {
	for k := range partyGroups {
		if strings.EqualFold(strings.TrimSpace(g), k) {
			return k
		}
	}
	return g
}

type nameBal struct {
	name string
	bal  int64
}

// nameBals reads all rows and closes the cursor before returning. The DB has one
// connection, so nothing (e.g. a party-code lookup) may query while a cursor is open.
func nameBals(db *store.DB, q string, args ...any) ([]nameBal, error) {
	rows, err := db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []nameBal
	for rows.Next() {
		var r nameBal
		if err := rows.Scan(&r.name, &r.bal); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
