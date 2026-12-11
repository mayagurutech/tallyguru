package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/mayagurutech/tallyguru/internal/mcp"
	"github.com/mayagurutech/tallyguru/internal/store"
	"github.com/mayagurutech/tallyguru/internal/syncjob"
	"github.com/mayagurutech/tallyguru/internal/tally"
	"github.com/mayagurutech/tallyguru/internal/write"
)

// Changes returns the alter/cancel/delete tool (separate module, off by default).
func Changes(e *Env) []mcp.Tool {
	return []mcp.Tool{{Name: "change_voucher",
		Description: "Alter, cancel or delete an existing voucher. Step 1: type, number (date if repeated), action; alter also lines [{ledger, dr|cr}]. " +
			"Shows before/after and a word. Step 2: draft_id + the word typed by the user; several at once: draft_ids, confirm = all the words typed once by the user.",
		InputSchema: json.RawMessage(`{"type":"object","properties":{` + companyProp +
			`,"action":{"type":"string","enum":["alter","cancel","delete"]},"type":{"type":"string"},"number":{"type":"string"},"date":{"type":"string"}` +
			`,"new_date":{"type":"string"},"narration":{"type":"string"},"lines":{"type":"array","items":{"type":"object"}}` +
			`,"draft_id":{"type":"integer"},"draft_ids":{"type":"array","items":{"type":"integer"}},"confirm":{"type":"string"},"allow":{"type":"string"}}}`),
		Handler: e.changeVoucher}}
}

func (e *Env) changeVoucher(a map[string]any) (string, error) {
	db, err := e.openWrite(a)
	if err != nil {
		return "", err
	}
	if raw, ok := a["draft_ids"].([]any); ok && len(raw) > 0 {
		return e.postChanges(db, raw, str(a, "confirm"), str(a, "allow"))
	}
	if id, ok := a["draft_id"].(float64); ok {
		if err := e.allowPost(db.Label.Company, str(a, "allow")); err != nil {
			db.Close()
			return "", err
		}
		return e.postChange(db, int64(id), str(a, "confirm"))
	}
	defer db.Close()
	bk, err := write.LoadBook(db.DB)
	if err != nil {
		return "", err
	}
	date := str(a, "date")
	if date != "" {
		if t, err := time.Parse("02-01-2006", date); err == nil {
			date = t.Format(time.DateOnly)
		}
	}
	before, guid, err := bk.FindVoucher(str(a, "type"), str(a, "number"), date)
	if err != nil {
		return "", err
	}
	var after *write.Voucher
	if str(a, "action") == "alter" {
		args := map[string]any{"type": before.Type, "date": str(a, "new_date"), "narration": str(a, "narration"), "lines": a["lines"]}
		if args["date"] == "" {
			args["date"] = before.Date
		}
		v, err := write.FromArgs(args)
		if err != nil {
			return "", err
		}
		after = &v
	}
	if after != nil && write.NeedsStockCheck(before.Base) && e.Tally != nil && db.Label.Source == store.Live {
		if t, err := time.Parse(time.DateOnly, before.Date); err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			if n, err := tally.StockLines(ctx, e.Tally, db.Label.Company, guid, t); err == nil {
				bk.StockLines = n
			}
			cancel()
		}
	}
	c, errs, warns := bk.NewChange(str(a, "action"), before, guid, after)
	if len(errs) > 0 {
		return "Not drafted:\n- " + strings.Join(errs, "\n- "), nil
	}
	if err := write.SaveChange(db.DB, &c); err != nil {
		return "", err
	}
	s := c.Preview()
	for _, w := range warns {
		s += "\nWarning: " + w
	}
	return s + "\nShow this to the user and ask them to type the word themselves. Take a Tally backup (Alt+Y) first.", nil
}

func (e *Env) postChange(db *store.DB, id int64, typed string) (string, error) {
	label, dir := db.Label, db.Label.Dir(e.Root)
	c, err := write.LoadChange(db.DB, id)
	if err != nil {
		db.Close()
		return "", err
	}
	if !strings.EqualFold(strings.TrimSpace(typed), c.Word) {
		db.Close()
		return fmt.Sprintf("Not posted: the confirmation word does not match. The user must type %s.", c.Word), nil
	}
	if label.Source != store.Live || e.Tally == nil {
		db.Close()
		return "", fmt.Errorf("posting needs the live company open in Tally")
	}
	// The voucher must still be as previewed.
	bk, err := write.LoadBook(db.DB)
	if err != nil {
		db.Close()
		return "", err
	}
	now, guid, err := bk.FindVoucher(c.Before.Type, c.Before.Number, c.Before.Date)
	db.Close()
	if err != nil || guid != c.GUID || !sameLines(now.Lines, c.Before.Lines) {
		return "Not posted: the voucher changed in Tally since the preview. Prepare the change again.", nil
	}
	if refuse, pre := e.preflight(label.Company); refuse != "" {
		return strings.Replace(refuse, "Drafts are kept", "The change draft is kept", 1) + warnLines(pre), nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	var res write.Result
	err = e.Tally.Do(ctx, write.ChangeXML(label.Company, c), func(r io.Reader) error {
		var e2 error
		res, e2 = write.ParseResult(r)
		return e2
	})
	if err != nil {
		return "", err
	}
	sres, serr := syncjob.Run(ctx, e.Tally, syncjob.Job{Root: e.Root, Company: label.Company, Source: label.Source})
	db, err = store.Open(e.Root, label)
	if err != nil {
		return "", err
	}
	defer db.Close()
	// Confirm from the refreshed books, not only from Tally's counters.
	var cancelled, n int
	var narr string
	db.QueryRow(`SELECT COUNT(*), COALESCE(MAX(cancelled),0), COALESCE(MAX(narration),'') FROM vouchers WHERE guid=?`, c.GUID).Scan(&n, &cancelled, &narr)
	done := false
	switch c.Action {
	case "delete":
		done = n == 0
	case "cancel":
		done = n == 1 && cancelled == 1
	case "alter":
		done = n == 1 && strings.Contains(narr, c.Marker())
	}
	entry := map[string]any{"action": c.Action, "guid": c.GUID, "before": c.Before, "after": c.After, "reply": res.String(), "company": label.Company}
	if !done && c.Action == "alter" {
		// A failed alter can still create a new voucher in Tally: find it by the marker and say so.
		var typ, num, g string
		if db.QueryRow(`SELECT type, number, guid FROM vouchers WHERE narration LIKE ? AND guid<>?`, "%"+c.Marker()+"%", c.GUID).Scan(&typ, &num, &g) == nil {
			write.Mark(db.DB, c.ID, "failed", g, "created new voucher instead of altering")
			entry["action"], entry["stray_guid"] = "alter_failed_created_new", g
			write.Log(dir, entry)
			return fmt.Sprintf("Not altered: Tally created a NEW voucher (%s no. %s) instead. Delete it (change_voucher delete), then report this.", typ, num), nil
		}
	}
	if !done {
		write.Mark(db.DB, c.ID, "failed", "", res.String())
		entry["action"] = c.Action + "_failed"
		write.Log(dir, entry)
		return fmt.Sprintf("Not done: Tally said %s. The voucher is unchanged in the books.", res), nil
	}
	write.Mark(db.DB, c.ID, "posted", c.GUID, "")
	write.Log(dir, entry)
	s := fmt.Sprintf("%s: %s %s no. %s done. Before-values kept in the write log.", label.Company, strings.ToUpper(c.Action[:1])+c.Action[1:], c.Before.Type, c.Before.Number)
	if serr != nil {
		s += fmt.Sprintf("\nWarning: local books not refreshed (%v).", serr)
	} else {
		s += "\n" + sres.TB.String()
	}
	return s, nil
}

// MaxChangeBatch caps how many alter/cancel/delete drafts one confirmation covers.
const MaxChangeBatch = 50

// postChanges posts several change drafts after ONE confirmation by the user: all the words
// typed once in the AI app (any order, separated by spaces or commas). Each change is still
// checked against Tally and posted on its own, as with draft_id.
func (e *Env) postChanges(db *store.DB, raw []any, typed, allow string) (string, error) {
	label := db.Label
	var cs []write.Change
	for _, x := range raw {
		id, ok := x.(float64)
		if !ok {
			db.Close()
			return "", fmt.Errorf("draft_ids must be numbers")
		}
		c, err := write.LoadChange(db.DB, int64(id))
		if err != nil {
			db.Close()
			return "", fmt.Errorf("change draft %d: %v", int64(id), err)
		}
		c.ID = int64(id)
		cs = append(cs, c)
	}
	db.Close()
	if len(cs) > MaxChangeBatch {
		return "", fmt.Errorf("%d changes: confirm at most %d at a time", len(cs), MaxChangeBatch)
	}
	if err := e.allowPost(label.Company, allow); err != nil {
		return "", err
	}
	{
		got := map[string]bool{}
		for _, w := range strings.FieldsFunc(strings.ToUpper(typed), func(r rune) bool { return r == ' ' || r == ',' || r == '\n' }) {
			got[w] = true
		}
		var missing []string
		for _, c := range cs {
			if !got[strings.ToUpper(c.Word)] {
				missing = append(missing, c.Word)
			}
		}
		if len(missing) > 0 {
			return fmt.Sprintf("Not posted: the user must type all the words once (any order): %s", strings.Join(missing, " ")), nil
		}
	}
	var b strings.Builder
	for _, c := range cs {
		db, err := store.Open(e.Root, label)
		if err != nil {
			return b.String(), err
		}
		db.Exec(write.Schema)
		s, err := e.postChange(db, c.ID, c.Word)
		if err != nil {
			s = "error: " + err.Error()
		}
		fmt.Fprintf(&b, "Draft %d: %s\n", c.ID, strings.SplitN(s, "\n", 2)[0])
	}
	return b.String(), nil
}

func sameLines(a, b []write.Line) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
