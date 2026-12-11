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
	"github.com/mayagurutech/tallyguru/internal/tbcheck"
	"github.com/mayagurutech/tallyguru/internal/write"
)

// BatchSize is how many vouchers go to Tally in one request.
const BatchSize = 50

const idsProp = `"ids":{"type":"string","description":"e.g. 3, 5-7"}`

// Accounting returns the voucher entry tools (Phase 5). Every write is draft -> preview -> post by ID.
func Accounting(e *Env) []mcp.Tool {
	return []mcp.Tool{
		{Name: "draft_voucher",
			Description: "Draft a voucher (not posted): checks, preview, id. lines [{ledger, dr|cr}] rupees; items: item invoice or stock journal (qty<0 out).",
			InputSchema: json.RawMessage(`{"type":"object","properties":{` + companyProp +
				`,"type":{"type":"string","description":"Payment, Receipt, Journal, Contra, Sales, Purchase, Credit Note..."}` +
				`,"date":{"type":"string"},"party":{"type":"string"},"reference":{"type":"string","description":"Bill no."}` +
				`,"narration":{"type":"string"}` +
				`,"lines":{"type":"array","items":{"type":"object","properties":{"ledger":{"type":"string"},"dr":{"type":"number"},"cr":{"type":"number"}}}}` +
				`,"items":{"type":"array","items":{"type":"object","properties":{"item":{"type":"string"},"qty":{"type":"number"},"rate":{"type":"number"},"ledger":{"type":"string"}}}}` +
				`,"override_duplicate":{"type":"boolean"}},"required":["type","date"]}`),
			Handler: e.draftVoucher},
		{Name: "drafts", Description: "Drafts: list, discard, status, or post ids once the user confirms (re-posts failed).",
			InputSchema: schema(`"action":{"type":"string","enum":["list","post","status","discard"]}`, idsProp, `"allow":{"type":"string"}`), Handler: e.drafts},
	}
}

// Masters returns the master create/alter tool (drafts post through post_drafts).
func Masters(e *Env) []mcp.Tool {
	return []mcp.Tool{{Name: "draft_master",
		Description: "Draft a master create/alter (not posted): preview, id. Alter changes only fields given.",
		InputSchema: json.RawMessage(`{"type":"object","properties":{` + companyProp +
			`,"kind":{"type":"string","enum":["ledger","group","stock_item","unit","cost_centre"]},"action":{"type":"string","enum":["create","alter"]}` +
			`,"name":{"type":"string"},"new_name":{"type":"string"},"parent":{"type":"string"},"opening_dr":{"type":"number"},"opening_cr":{"type":"number"}` +
			`,"gstin":{"type":"string"},"state":{"type":"string"},"unit":{"type":"string"},"hsn":{"type":"string"}},"required":["kind","name"]}`),
		Handler: e.draftMaster}}
}

// openWrite opens a company's local drafts, statements and rules (any company: nothing goes
// to Tally here). Posting to Tally is guarded separately by allowPost.
func (e *Env) openWrite(a map[string]any) (*store.DB, error) {
	db, err := e.open(a, false)
	if err != nil {
		return nil, err
	}
	db.Exec(write.Schema)
	return db, nil
}

const postHint = "\nShow this to the user. Post only after they confirm (drafts action post). Take a Tally backup (Alt+Y) before posting."

func (e *Env) withWarnings(s string, warns []string) string {
	for _, w := range warns {
		s += "\nWarning: " + w
	}
	return s + e.hint("post", postHint, "\nPost only after the user confirms.")
}

func (e *Env) draftVoucher(a map[string]any) (string, error) {
	v, err := write.FromArgs(a)
	if err != nil {
		return "", err
	}
	var db *store.DB
	var errs, warns []string
	for try := 0; ; try++ {
		if db, err = e.openWrite(a); err != nil {
			return "", err
		}
		bk, err := write.LoadBook(db.DB)
		if err != nil {
			db.Close()
			return "", err
		}
		errs, warns = bk.Check(&v)
		// A ledger just created or renamed in Tally: check Tally again now (not after the
		// usual minute) and retry once, so the new ledger is found.
		if try > 0 || !mentionsNotFound(errs) || !e.recheckNow() {
			break
		}
		db.Close()
	}
	defer db.Close()
	if len(errs) > 0 {
		return "Not drafted:\n- " + strings.Join(errs, "\n- "), nil
	}
	if err := write.Save(db.DB, &v); err != nil {
		return "", err
	}
	return e.withWarnings(v.Preview(), warns), nil
}

func (e *Env) draftMaster(a map[string]any) (string, error) {
	m, err := write.MasterFromArgs(a)
	if err != nil {
		return "", err
	}
	db, err := e.openWrite(a)
	if err != nil {
		return "", err
	}
	defer db.Close()
	bk, err := write.LoadBook(db.DB)
	if err != nil {
		return "", err
	}
	errs, warns := bk.CheckMaster(&m)
	if m.Opening != nil && m.Kind == write.KLedger {
		if strings.EqualFold(m.Name, tbcheck.PLLedger) {
			warns = append(warns, "Profit & Loss A/c opening must be the accumulated profit from last year's books, never a balancing figure. "+
				"If the openings do not tally, check closing stock first: carry forward Tally's closing stock value (trial_balance shows it), not the stock ledger's entries.")
		}
		sl, _ := db.StockLedgers()
		if _, stock := sl[m.Name]; stock && db.HasStockItems() {
			errs = append(errs, fmt.Sprintf("%s is a Stock-in-Hand ledger in a company that keeps inventory: its opening comes from the stock items' opening "+
				"quantity and value (set them on the items in Tally), not from the ledger. Their total must equal last year's closing stock.", m.Name))
		}
	}
	if len(errs) > 0 {
		return "Not drafted:\n- " + strings.Join(errs, "\n- "), nil
	}
	if err := write.SaveMaster(db.DB, &m); err != nil {
		return "", err
	}
	return e.withWarnings(m.Preview(), warns), nil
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
		n, err := write.Discard(db.DB, ids) // any kind, change drafts too: discarding posts nothing
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Discarded %d draft(s).", n), nil
	}
	ds, err := write.Pending(db.DB)
	if err != nil {
		return "", err
	}
	if len(ds) == 0 {
		return "No drafts waiting.", nil
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%d draft(s) open:\nId | Status | Date | What | Party / name | Amount\n", len(ds))
	for i, d := range ds {
		if i == e.top(a) {
			fmt.Fprintf(&b, "... %d more\n", len(ds)-i)
			break
		}
		if d.M != nil {
			verb := "create"
			if d.M.Alter {
				verb = "alter"
			}
			fmt.Fprintf(&b, "%d | %s | - | %s %s | %s | -\n", d.ID, statusText(d), verb, strings.ReplaceAll(d.M.Kind, "_", " "), d.M.Name)
			continue
		}
		v := d.V
		fmt.Fprintf(&b, "%d | %s | %s | %s | %s | %s\n", v.ID, statusText(d), v.Date, v.Type, dash(v.Party), amt(v.Total()))
	}
	return strings.TrimSpace(b.String()), nil
}

// postDrafts posts masters first (one request each), refreshes the books, then re-checks and
// posts vouchers in batches. Each voucher is confirmed by its narration marker after the sync.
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
	if err := e.allowPost(db.Label.Company, str(a, "allow")); err != nil {
		db.Close()
		return "", err
	}
	label, dir := db.Label, db.Label.Dir(e.Root)
	if label.Source != store.Live {
		db.Close()
		return "", fmt.Errorf("%s is a backup copy; posting needs the live company open in Tally", label.Company)
	}
	ds, err := write.Load(db.DB, ids)
	if err != nil {
		db.Close()
		return "", err
	}
	refuse, pre := e.preflight(label.Company)
	if refuse != "" {
		db.Close()
		return refuse + warnLines(pre), nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	var syncErr error
	var syncRes syncjob.Result
	resync := func() {
		syncRes, syncErr = syncjob.Run(ctx, e.Tally, syncjob.Job{Root: e.Root, Company: label.Company, Source: label.Source})
	}
	// A draft whose earlier post was cut off may already be in Tally: refresh the books and look
	// for its marker before sending it again, so it is never posted twice.
	var out []string
	var unsure []write.Voucher
	for _, d := range ds {
		if d.V != nil && write.Unsure(d.Status) {
			unsure = append(unsure, *d.V)
		}
	}
	already := map[int64]bool{}
	if len(unsure) > 0 {
		db.Close()
		resync()
		if syncErr != nil {
			return fmt.Sprintf("Nothing posted: drafts %s may already be in Tally and the books could not be refreshed to check (%v). Try again.", idList(unsure), syncErr), nil
		}
		db, err = store.Open(e.Root, label)
		if err != nil {
			return "", err
		}
		for id, g := range write.FindPosted(db.DB, unsure) {
			write.Mark(db.DB, id, "posted", g, "found in Tally on re-check")
			already[id] = true
			no, dt, _ := write.PostedVoucher(db.DB, g)
			out = append(out, fmt.Sprintf("Draft %d was already in Tally (no. %s, %s): not posted again.", id, dash(no), dt))
		}
	}
	var ms []write.Master
	var vs []write.Voucher
	for _, d := range ds {
		if d.M != nil {
			ms = append(ms, *d.M)
		} else if !already[d.ID] {
			vs = append(vs, *d.V)
		}
	}
	bk, err := write.LoadBook(db.DB)
	if err != nil {
		db.Close()
		return "", err
	}
	var bad []string
	for i := range ms {
		if errs, _ := bk.CheckMaster(&ms[i]); len(errs) > 0 {
			bad = append(bad, fmt.Sprintf("draft %d: %s", ms[i].ID, strings.Join(errs, "; ")))
		}
	}
	if len(ms) == 0 { // with new masters in the same post, vouchers are checked after them
		for i := range vs {
			if errs, _ := bk.Check(&vs[i]); len(errs) > 0 {
				bad = append(bad, fmt.Sprintf("draft %d: %s", vs[i].ID, strings.Join(errs, "; ")))
			}
		}
	}
	db.Close()
	if len(bad) > 0 {
		return "Nothing posted. Fix or discard:\n- " + strings.Join(bad, "\n- "), nil
	}

	post := func(body string) (write.Result, error) {
		var res write.Result
		err := e.Tally.Do(ctx, body, func(r io.Reader) error {
			var e2 error
			res, e2 = write.ParseResult(r)
			return e2
		})
		return res, err
	}

	// 1. Masters, one request each so each result is known.
	var mOK, mBad []string
	for _, m := range ms {
		res, err := post(write.MasterXML(label.Company, m))
		ok := err == nil && res.Created+res.Altered > 0 && res.Errors+res.Exceptions == 0
		msg := fmt.Sprint(err)
		if err == nil {
			msg = res.String()
		}
		db2, _ := store.Open(e.Root, label)
		if ok {
			write.Mark(db2.DB, m.ID, "posted", "", "")
			mOK = append(mOK, fmt.Sprint(m.ID))
			write.Log(dir, map[string]any{"action": "master", "draft": m, "company": label.Company})
		} else {
			st := "failed" // Tally answered and refused
			if err != nil {
				st, msg = "unknown", "no reply from Tally: "+msg // may or may not have reached Tally
			}
			write.Mark(db2.DB, m.ID, st, "", msg)
			mBad = append(mBad, fmt.Sprintf("%d (%s)", m.ID, msg))
			write.Log(dir, map[string]any{"action": "master_failed", "draft": m, "reply": msg, "company": label.Company})
		}
		db2.Close()
	}
	if len(ms) > 0 {
		out = append(out, fmt.Sprintf("Masters posted %d of %d.", len(mOK), len(ms)))
		if len(mBad) > 0 {
			out = append(out, "Masters not posted: "+strings.Join(mBad, "; "))
		}
		resync()
	}

	// 2. Vouchers: re-check after new masters, then batches.
	if len(vs) > 0 {
		db, err = store.Open(e.Root, label)
		if err != nil {
			return "", err
		}
		if len(ms) > 0 {
			bk, _ = write.LoadBook(db.DB)
			var keep []write.Voucher
			for i := range vs {
				if errs, _ := bk.Check(&vs[i]); len(errs) > 0 {
					out = append(out, fmt.Sprintf("Draft %d not posted: %s", vs[i].ID, strings.Join(errs, "; ")))
				} else {
					keep = append(keep, vs[i])
				}
			}
			vs = keep
		}
		var replies []string
		why := map[int64]string{}  // per-draft outcome when not found after the sync: "status|reason"
		unsent := map[int64]bool{} // never sent: back to draft
		for i := 0; i < len(vs); i += BatchSize {
			batch := vs[i:min(i+BatchSize, len(vs))]
			for _, v := range batch {
				write.Mark(db.DB, v.ID, "sending", "", "post started "+time.Now().Format("02 Jan 15:04"))
			}
			res, err := post(write.VouchersXML(label.Company, batch))
			n := i/BatchSize + 1
			switch {
			case err != nil:
				r := fmt.Sprintf("batch %d: no reply from Tally (%v)", n, err)
				replies = append(replies, r)
				for _, v := range batch {
					why[v.ID] = "unknown|" + r
				}
				for _, v := range vs[i+len(batch):] {
					unsent[v.ID] = true
				}
			case res.Errors+res.Exceptions > 0:
				r := fmt.Sprintf("batch %d: %s", n, res)
				replies = append(replies, r)
				for _, v := range batch {
					why[v.ID] = "failed|" + r
				}
			default:
				for _, v := range batch {
					why[v.ID] = "unknown|Tally accepted the batch (" + res.String() + ") but the voucher was not found after the refresh"
				}
			}
			if err != nil {
				break
			}
		}
		db.Close()
		if len(vs) > 0 {
			resync()
			db, err = store.Open(e.Root, label)
			if err != nil {
				return "", err
			}
			found := write.FindPosted(db.DB, vs)
			if syncErr != nil { // books not refreshed: nothing can be confirmed either way
				for _, v := range vs {
					if !unsent[v.ID] {
						why[v.ID] = "unknown|books not refreshed after posting (" + syncErr.Error() + ")"
					}
				}
			}
			var ok, failed, unknown, kept []string
			for _, v := range vs {
				if unsent[v.ID] {
					write.Mark(db.DB, v.ID, "draft", "", "not sent: an earlier batch got no reply")
					kept = append(kept, fmt.Sprint(v.ID))
					continue
				}
				if g, hit := found[v.ID]; hit {
					write.Mark(db.DB, v.ID, "posted", g, "")
					ok = append(ok, fmt.Sprint(v.ID))
					write.Log(dir, map[string]any{"action": "create", "draft": v, "guid": g, "company": label.Company})
				} else {
					st, msg, _ := strings.Cut(why[v.ID], "|")
					write.Mark(db.DB, v.ID, st, "", msg)
					if st == "failed" {
						failed = append(failed, fmt.Sprint(v.ID))
					} else {
						unknown = append(unknown, fmt.Sprint(v.ID))
					}
					write.Log(dir, map[string]any{"action": "create_" + st, "draft": v, "reply": msg, "company": label.Company})
				}
			}
			db.Close()
			s := fmt.Sprintf("Vouchers posted %d of %d.", len(ok), len(vs))
			if len(failed) > 0 {
				s += fmt.Sprintf("\nRefused by Tally (drafts kept; fix and post again): %s.", strings.Join(failed, ", "))
			}
			if len(unknown) > 0 {
				s += fmt.Sprintf("\nUnknown, check (drafts %s): not confirmed in Tally. Run drafts action status first; posting them again re-checks Tally, so they are never doubled.", strings.Join(unknown, ", "))
			}
			if len(kept) > 0 {
				s += fmt.Sprintf("\nNot sent (still drafts): %s.", strings.Join(kept, ", "))
			}
			if len(replies) > 0 {
				s += "\nTally said: " + strings.Join(replies, "; ")
			}
			out = append(out, s)
		}
	}
	out = append([]string{label.Company + ":"}, out...)
	for _, w := range pre {
		out = append(out, "Warning: "+w)
	}
	if syncErr != nil {
		out = append(out, fmt.Sprintf("Warning: local books not refreshed (%v); run sync_now.", syncErr))
	} else if syncRes.Mode != "" {
		out = append(out, syncRes.TB.String())
	}
	return strings.Join(out, "\n"), nil
}

// PostTools is the drafts tool alone (masters without voucher entry).
func PostTools(e *Env) []mcp.Tool { return Accounting(e)[1:] }

func (e *Env) drafts(a map[string]any) (string, error) {
	if g, ok := strings.CutPrefix(str(a, "ids"), "group:"); ok {
		db, err := e.openWrite(a)
		if err != nil {
			return "", err
		}
		ids, err := write.GroupIDs(db.DB, strings.TrimSpace(g))
		db.Close()
		if err != nil {
			return "", err
		}
		var s []string
		for _, id := range ids {
			s = append(s, fmt.Sprint(id))
		}
		a["ids"] = strings.Join(s, ",")
	}
	switch str(a, "action") {
	case "post":
		return e.posts.run("posting drafts "+str(a, "ids"), func() (string, error) { return e.postDrafts(a) })
	case "status":
		return e.posts.run("checking drafts "+str(a, "ids"), func() (string, error) { return e.draftStatus(a) })
	case "discard":
		a["discard"] = str(a, "ids")
	}
	s, err := e.listDrafts(a)
	return e.posts.take() + s, err
}

func statusText(d write.Draft) string {
	switch {
	case d.Status == "draft" || d.Status == "":
		return "draft"
	case write.Unsure(d.Status):
		return "unknown, check"
	case d.Msg != "":
		return d.Status + " (" + d.Msg + ")"
	}
	return d.Status
}

func warnLines(ws []string) string {
	s := ""
	for _, w := range ws {
		s += "\nWarning: " + w
	}
	return s
}

func idList(vs []write.Voucher) string {
	var s []string
	for _, v := range vs {
		s = append(s, fmt.Sprint(v.ID))
	}
	return strings.Join(s, ", ")
}

// draftStatus reports each draft as draft, posted (voucher no.), failed (reason) or unknown.
// Drafts that may be in Tally are checked by refreshing the books and looking for their marker.
func (e *Env) draftStatus(a map[string]any) (string, error) {
	ids, err := write.IDs(a["ids"])
	if err != nil {
		return "", err
	}
	db, err := e.openWrite(a)
	if err != nil {
		return "", err
	}
	label := db.Label
	var check []write.Voucher
	for _, id := range ids {
		st, _, _, err := write.Status(db.DB, id)
		if err != nil {
			db.Close()
			return "", err
		}
		if st == "failed" || write.Unsure(st) {
			if ds, err := write.Load(db.DB, []int64{id}); err == nil && ds[0].V != nil {
				check = append(check, *ds[0].V)
			}
		}
	}
	note := ""
	if len(check) > 0 && e.Tally != nil && label.Source == store.Live {
		db.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
		_, serr := syncjob.Run(ctx, e.Tally, syncjob.Job{Root: e.Root, Company: label.Company, Source: label.Source})
		cancel()
		if db, err = store.Open(e.Root, label); err != nil {
			return "", err
		}
		if serr != nil {
			note = fmt.Sprintf("\nCould not check Tally (%v): unknown drafts stay unknown.", serr)
		} else {
			for id, g := range write.FindPosted(db.DB, check) {
				write.Mark(db.DB, id, "posted", g, "found in Tally on re-check")
			}
			for _, v := range check {
				if st, _, _, _ := write.Status(db.DB, v.ID); write.Unsure(st) {
					write.Mark(db.DB, v.ID, "failed", "", "not found in Tally after a refresh: safe to post again")
				}
			}
		}
	}
	defer db.Close()
	var b strings.Builder
	b.WriteString("Id | Status | Detail")
	for _, id := range ids {
		st, g, msg, _ := write.Status(db.DB, id)
		switch {
		case st == "posted" && g != "":
			no, dt, typ := write.PostedVoucher(db.DB, g)
			msg = fmt.Sprintf("%s no. %s, %s (Tally id %s)", typ, dash(no), dt, g)
		case write.Unsure(st):
			st = "unknown, check"
		}
		fmt.Fprintf(&b, "\n%d | %s | %s", id, st, dash(msg))
	}
	return b.String() + note, nil
}
