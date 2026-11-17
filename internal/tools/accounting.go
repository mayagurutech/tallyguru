package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/mayagurutech/tallyguru/internal/config"
	"github.com/mayagurutech/tallyguru/internal/mcp"
	"github.com/mayagurutech/tallyguru/internal/store"
	"github.com/mayagurutech/tallyguru/internal/syncjob"
	"github.com/mayagurutech/tallyguru/internal/write"
)

// BatchSize is how many vouchers go to Tally in one request.
const BatchSize = 50

// Accounting returns the voucher entry tools (Phase 5). Every write is draft -> preview -> post by ID.
func Accounting(e *Env) []mcp.Tool {
	return []mcp.Tool{
		{Name: "draft_voucher",
			Description: "Prepare one voucher (not posted). Checks ledgers, balance, date, duplicates, GST, TDS; returns a preview and draft id. " +
				"lines: [{ledger, dr|cr}] in rupees. Item invoice: items [{item, qty, unit, rate, ledger}] plus the other lines.",
			InputSchema: json.RawMessage(`{"type":"object","properties":{` + companyProp +
				`,"type":{"type":"string","description":"Voucher type, e.g. Payment, Receipt, Journal, Contra, Sales, Purchase, Credit Note, Debit Note"}` +
				`,"date":{"type":"string","description":"YYYY-MM-DD"},"party":{"type":"string"},"reference":{"type":"string","description":"Bill / invoice no."}` +
				`,"number":{"type":"string"},"narration":{"type":"string"}` +
				`,"lines":{"type":"array","items":{"type":"object","properties":{"ledger":{"type":"string"},"dr":{"type":"number"},"cr":{"type":"number"}}}}` +
				`,"items":{"type":"array","items":{"type":"object","properties":{"item":{"type":"string"},"qty":{"type":"number"},"unit":{"type":"string"},"rate":{"type":"number"},"ledger":{"type":"string"}}}}` +
				`,"override_duplicate":{"type":"boolean"}},"required":["type","date","lines"]}`),
			Handler: e.draftVoucher},
		{Name: "list_drafts", Description: "Drafts waiting to be posted. discard: ids to drop.",
			InputSchema: schema(`"discard":{"type":"string","description":"e.g. 3, 5-7"}`), Handler: e.listDrafts},
		{Name: "post_drafts", Description: "Post previewed drafts to Tally by id, only after the user confirms the preview.",
			InputSchema: json.RawMessage(`{"type":"object","properties":{` + companyProp +
				`,"ids":{"type":"string","description":"e.g. 3, 5-7"}},"required":["ids"]}`),
			Handler: e.postDrafts},
	}
}

// openWrite opens a company for writing: the read checks plus the write guard.
func (e *Env) openWrite(a map[string]any) (*store.DB, error) {
	db, err := e.open(a, false)
	if err != nil {
		return nil, err
	}
	if err := config.CheckWrite(db.Label.Company); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func (e *Env) draftVoucher(a map[string]any) (string, error) {
	v, err := write.FromArgs(a)
	if err != nil {
		return "", err
	}
	db, err := e.openWrite(a)
	if err != nil {
		return "", err
	}
	defer db.Close()
	db.Exec(write.Schema)
	bk, err := write.LoadBook(db.DB)
	if err != nil {
		return "", err
	}
	errs, warns := bk.Check(&v)
	if len(errs) > 0 {
		return "Not drafted:\n- " + strings.Join(errs, "\n- "), nil
	}
	if err := write.Save(db.DB, &v); err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString(v.Preview())
	for _, w := range warns {
		b.WriteString("\nWarning: " + w)
	}
	b.WriteString("\nShow this to the user. Post only after they confirm (post_drafts). Take a Tally backup (Alt+Y) before posting.")
	return b.String(), nil
}

func (e *Env) listDrafts(a map[string]any) (string, error) {
	db, err := e.openWrite(a)
	if err != nil {
		return "", err
	}
	defer db.Close()
	if s := str(a, "discard"); s != "" {
		ids, err := write.IDs(s)
		if err != nil {
			return "", err
		}
		vs, err := write.Load(db.DB, ids)
		if err != nil {
			return "", err
		}
		for _, v := range vs {
			write.Mark(db.DB, v.ID, "discarded", "", "")
		}
		return fmt.Sprintf("Discarded %d draft(s).", len(vs)), nil
	}
	vs, err := write.Pending(db.DB)
	if err != nil {
		return "", err
	}
	if len(vs) == 0 {
		return "No drafts waiting.", nil
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%d draft(s) waiting:\nId | Date | Type | Party | Amount\n", len(vs))
	for i, v := range vs {
		if i == e.top(a) {
			fmt.Fprintf(&b, "... %d more\n", len(vs)-i)
			break
		}
		var dr int64
		for _, l := range v.Lines {
			if l.Amount < 0 {
				dr -= l.Amount
			}
		}
		for _, it := range v.Items {
			if it.Amount < 0 {
				dr -= it.Amount
			}
		}
		fmt.Fprintf(&b, "%d | %s | %s | %s | %s\n", v.ID, v.Date, v.Type, dash(v.Party), amt(dr))
	}
	return strings.TrimSpace(b.String()), nil
}

func (e *Env) postDrafts(a map[string]any) (string, error) {
	ids, err := write.IDs(a["ids"])
	if err != nil {
		return "", err
	}
	if e.Tally == nil {
		return "", fmt.Errorf("Tally is not connected")
	}
	db, err := e.openWrite(a)
	if err != nil {
		return "", err
	}
	label, dir := db.Label, db.Label.Dir(e.Root)
	if label.Source != store.Live {
		db.Close()
		return "", fmt.Errorf("%s is a backup copy; posting needs the live company open in Tally", label.Company)
	}
	vs, err := write.Load(db.DB, ids)
	if err != nil {
		db.Close()
		return "", err
	}
	// Re-check every draft against the latest books (masters may have changed since the preview).
	bk, err := write.LoadBook(db.DB)
	if err != nil {
		db.Close()
		return "", err
	}
	var bad []string
	for i := range vs {
		if errs, _ := bk.Check(&vs[i]); len(errs) > 0 {
			bad = append(bad, fmt.Sprintf("draft %d: %s", vs[i].ID, strings.Join(errs, "; ")))
		}
	}
	if len(bad) > 0 {
		db.Close()
		return "Nothing posted. Fix or discard:\n- " + strings.Join(bad, "\n- "), nil
	}
	db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	var replies []string
	for i := 0; i < len(vs); i += BatchSize {
		batch := vs[i:min(i+BatchSize, len(vs))]
		var res write.Result
		err := e.Tally.Do(ctx, write.VouchersXML(label.Company, batch), func(r io.Reader) error {
			var e2 error
			res, e2 = write.ParseResult(r)
			return e2
		})
		if err != nil {
			replies = append(replies, fmt.Sprintf("batch %d: %v", i/BatchSize+1, err))
			break
		}
		replies = append(replies, fmt.Sprintf("batch %d: %s", i/BatchSize+1, res))
	}
	// Bring the new vouchers into the local books, then match each draft by its marker.
	syncRes, syncErr := syncjob.Run(ctx, e.Tally, syncjob.Job{Root: e.Root, Company: label.Company, Source: label.Source})
	db, err = store.Open(e.Root, label)
	if err != nil {
		return "", err
	}
	defer db.Close()
	found := write.FindPosted(db.DB, vs)
	var ok, failed []string
	for _, v := range vs {
		if g, hit := found[v.ID]; hit {
			write.Mark(db.DB, v.ID, "posted", g, "")
			ok = append(ok, fmt.Sprint(v.ID))
			write.Log(dir, map[string]any{"action": "create", "draft": v, "guid": g, "company": label.Company})
		} else {
			msg := strings.Join(replies, "; ")
			write.Mark(db.DB, v.ID, "failed", "", msg)
			failed = append(failed, fmt.Sprint(v.ID))
			write.Log(dir, map[string]any{"action": "create_failed", "draft": v, "reply": msg, "company": label.Company})
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Posted %d of %d to %s.", len(ok), len(vs), label.Company)
	if len(ok) > 0 {
		fmt.Fprintf(&b, " Posted drafts: %s.", strings.Join(ok, ", "))
	}
	if len(failed) > 0 {
		fmt.Fprintf(&b, "\nNot posted: %s. Tally said: %s", strings.Join(failed, ", "), strings.Join(replies, "; "))
	}
	if syncErr != nil {
		fmt.Fprintf(&b, "\nWarning: local books not refreshed (%v); run sync_now.", syncErr)
	} else {
		b.WriteString("\n" + syncRes.TB.String())
	}
	return b.String(), nil
}
