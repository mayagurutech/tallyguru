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
			"Shows before/after and a word. Step 2: draft_id + the word typed by the user. Two or more: always vouchers [{type, number, ...}], then draft_ids + the one batch word typed by the user.",
		InputSchema: json.RawMessage(`{"type":"object","properties":{` + companyProp +
			`,"action":{"type":"string","enum":["alter","cancel","delete"]},"type":{"type":"string"},"number":{"type":"string"},"date":{"type":"string"}` +
			`,"new_date":{"type":"string"},"narration":{"type":"string"},"lines":{"type":"array","items":{"type":"object"}}` +
			`,"vouchers":{"type":"array","items":{"type":"object"}},"draft_id":{"type":"integer"},"draft_ids":{"type":"array","items":{"type":"integer"}},"confirm":{"type":"string"},"allow":{"type":"string"}}}`),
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
	// Several vouchers in one call: each item has the same fields as a single change
	// (action may be given once for all). One preview, one confirmation, one sync.
	if raw, ok := a["vouchers"].([]any); ok && len(raw) > 0 {
		if len(raw) > MaxChangeBatch {
			return "", fmt.Errorf("%d vouchers: send at most %d per call", len(raw), MaxChangeBatch)
		}
		var b strings.Builder
		var ids []string
		var cs []write.Change
		for i, x := range raw {
			m, _ := x.(map[string]any)
			if m == nil {
				return "", fmt.Errorf("vouchers[%d] must be an object", i)
			}
			if str(m, "action") == "" {
				m["action"] = str(a, "action")
			}
			c, msg, err := e.draftChange(db, bk, m)
			if err != nil {
				msg = err.Error()
			}
			if c == nil {
				fmt.Fprintf(&b, "Voucher %d (%s no. %s): not drafted: %s\n\n", i+1, str(m, "type"), str(m, "number"), msg)
				continue
			}
			b.WriteString(msg + "\n\n")
			ids, cs = append(ids, fmt.Sprint(c.ID)), append(cs, *c)
		}
		if len(cs) == 1 {
			fmt.Fprintf(&b, "To post: draft_id %s, and the user types: %s", ids[0], cs[0].Word)
		} else if len(cs) > 1 {
			fmt.Fprintf(&b, "To post all %d: draft_ids [%s], and the user types this one batch word: %s", len(cs), strings.Join(ids, ", "), write.BatchWord(cs))
		}
		return b.String() + e.changeHint(), nil
	}
	_, s, err := e.draftChange(db, bk, a)
	if err != nil || strings.HasPrefix(s, "Not drafted") {
		return s, err
	}
	return s + e.changeHint(), nil
}

func (e *Env) changeHint() string {
	return e.hint("change", "\nShow this to the user and ask them to type the word(s) themselves. Take a Tally backup (Alt+Y) first. For 2 or more vouchers use vouchers [...] in one call.",
		"\nUser types the word(s).")
}

// draftChange prepares one alter/cancel/delete draft from its arguments: the voucher as it is
// now, the change, warnings and the word. A nil change means it was refused (see the message).
func (e *Env) draftChange(db *store.DB, bk *write.Book, a map[string]any) (*write.Change, string, error) {
	bk.StockLines = 0 // per voucher (set below for an alter that needs it)
	date := str(a, "date")
	if date != "" {
		if t, err := time.Parse("02-01-2006", date); err == nil {
			date = t.Format(time.DateOnly)
		}
	}
	before, guid, err := bk.FindVoucher(str(a, "type"), str(a, "number"), date)
	if err != nil {
		return nil, "", err
	}
	var after *write.Voucher
	if str(a, "action") == "alter" {
		args := map[string]any{"type": before.Type, "date": str(a, "new_date"), "narration": str(a, "narration"), "lines": a["lines"]}
		if args["date"] == "" {
			args["date"] = before.Date
		}
		v, err := write.FromArgs(args)
		if err != nil {
			return nil, "", err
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
		return nil, "Not drafted:\n- " + strings.Join(errs, "\n- "), nil
	}
	if err := write.SaveChange(db.DB, &c); err != nil {
		return nil, "", err
	}
	s := c.Preview()
	for _, w := range warns {
		s += "\nWarning: " + w
	}
	return &c, s, nil
}

func (e *Env) postChange(db *store.DB, id int64, typed string) (string, error) {
	c, err := write.LoadChange(db.DB, id)
	if err != nil {
		db.Close()
		return "", err
	}
	c.ID = id
	if !strings.EqualFold(strings.TrimSpace(typed), c.Word) {
		db.Close()
		return fmt.Sprintf("Not posted: the confirmation word does not match. The user must type %s.", c.Word), nil
	}
	msgs, tail, err := e.postChangeSet(db, []write.Change{c})
	if err != nil {
		return "", err
	}
	return msgs[0] + tail, nil
}

// postChangeSet sends confirmed change drafts to Tally one by one, then syncs the books ONCE
// and confirms each change from the refreshed books. Syncing once per batch (not per voucher)
// is what keeps many alters/deletes fast: a delete makes the sync sweep the months again.
// Closes db. Returns one message per change and a closing line (trial balance or warning).
func (e *Env) postChangeSet(db *store.DB, cs []write.Change) ([]string, string, error) {
	label, dir := db.Label, db.Label.Dir(e.Root)
	msgs := make([]string, len(cs))
	if label.Source != store.Live || e.Tally == nil {
		db.Close()
		return nil, "", fmt.Errorf("posting needs the live company open in Tally")
	}
	// Each voucher must still be as previewed.
	bk, err := write.LoadBook(db.DB)
	if err != nil {
		db.Close()
		return nil, "", err
	}
	ok := make([]bool, len(cs))
	any := false
	for i, c := range cs {
		now, guid, err := bk.FindVoucher(c.Before.Type, c.Before.Number, c.Before.Date)
		if err != nil || guid != c.GUID || !sameLines(now.Lines, c.Before.Lines) {
			msgs[i] = "Not posted: the voucher changed in Tally since the preview. Prepare the change again."
			continue
		}
		ok[i], any = true, true
	}
	db.Close()
	if !any {
		return msgs, "", nil
	}
	if refuse, pre := e.preflight(label.Company); refuse != "" {
		refuse = strings.Replace(refuse, "Drafts are kept", "The change drafts are kept", 1) + warnLines(pre)
		for i := range cs {
			if ok[i] {
				msgs[i] = refuse
			}
		}
		return msgs, "", nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	res := make([]write.Result, len(cs))
	for i, c := range cs {
		if !ok[i] {
			continue
		}
		err := e.Tally.Do(ctx, write.ChangeXML(label.Company, c), func(r io.Reader) error {
			var e2 error
			res[i], e2 = write.ParseResult(r)
			return e2
		})
		if err != nil {
			msgs[i], ok[i] = "error: "+err.Error()+" (the sync below shows whether Tally took it)", true
		}
	}
	var touched []time.Time
	for i, c := range cs {
		if !ok[i] {
			continue
		}
		for _, d := range []string{c.Before.Date, afterDate(c)} {
			if t, err := time.Parse(time.DateOnly, d); err == nil {
				touched = append(touched, t)
			}
		}
	}
	sres, serr := syncjob.Run(ctx, e.Tally, syncjob.Job{Root: e.Root, Company: label.Company, Source: label.Source, Touched: touched})
	db, err = store.Open(e.Root, label)
	if err != nil {
		return msgs, "", err
	}
	defer db.Close()
	for i, c := range cs {
		if ok[i] {
			msgs[i] = confirmChange(db, dir, label.Company, c, res[i])
		}
	}
	tail := ""
	if serr != nil {
		tail = fmt.Sprintf("\nWarning: local books not refreshed (%v).", serr)
	} else {
		tail = "\n" + sres.TB.String()
	}
	return msgs, tail, nil
}

func afterDate(c write.Change) string {
	if c.After == nil {
		return ""
	}
	return c.After.Date
}

// confirmChange checks one change in the refreshed books, marks the draft and writes the log.
func confirmChange(db *store.DB, dir, company string, c write.Change, res write.Result) string {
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
	entry := map[string]any{"action": c.Action, "guid": c.GUID, "before": c.Before, "after": c.After, "reply": res.String(), "company": company}
	if !done && c.Action == "alter" {
		// A failed alter can still create a new voucher in Tally: find it by the marker and say so.
		var typ, num, g string
		if db.QueryRow(`SELECT type, number, guid FROM vouchers WHERE narration LIKE ? AND guid<>?`, "%"+c.Marker()+"%", c.GUID).Scan(&typ, &num, &g) == nil {
			write.Mark(db.DB, c.ID, "failed", g, "created new voucher instead of altering")
			entry["action"], entry["stray_guid"] = "alter_failed_created_new", g
			write.Log(dir, entry)
			return fmt.Sprintf("Not altered: Tally created a NEW voucher (%s no. %s) instead. Delete it (change_voucher delete), then report this.", typ, num)
		}
	}
	if !done {
		write.Mark(db.DB, c.ID, "failed", "", res.String())
		entry["action"] = c.Action + "_failed"
		write.Log(dir, entry)
		return fmt.Sprintf("Not done: Tally said %s. The voucher is unchanged in the books.", res)
	}
	write.Mark(db.DB, c.ID, "posted", c.GUID, "")
	write.Log(dir, entry)
	return fmt.Sprintf("%s: %s %s no. %s done. Before-values kept in the write log.", company, strings.ToUpper(c.Action[:1])+c.Action[1:], c.Before.Type, c.Before.Number)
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
		if !(len(cs) > 1 && got[write.BatchWord(cs)]) {
			var missing []string
			for _, c := range cs {
				if !got[strings.ToUpper(c.Word)] {
					missing = append(missing, c.Word)
				}
			}
			if len(missing) > 0 {
				if len(cs) > 1 {
					return fmt.Sprintf("Not posted: the user must type the batch word: %s", write.BatchWord(cs)), nil
				}
				return fmt.Sprintf("Not posted: the user must type: %s", strings.Join(missing, " ")), nil
			}
		}
	}
	db, err := store.Open(e.Root, label)
	if err != nil {
		return "", err
	}
	db.Exec(write.Schema)
	msgs, tail, err := e.postChangeSet(db, cs)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	for i, c := range cs {
		fmt.Fprintf(&b, "Draft %d: %s\n", c.ID, msgs[i])
	}
	return strings.TrimRight(b.String(), "\n") + tail, nil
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
