package tools

import (
	"strings"
	"testing"

	"github.com/mayagurutech/tallyguru/internal/tally"
	"github.com/mayagurutech/tallyguru/internal/write"
)

// Several change drafts are confirmed once: by all the words typed together in the AI app.
// A missing word posts nothing.
func TestChangeBatchConfirm(t *testing.T) {
	e, db := env(t)
	authorise(t, e)
	var ids []any
	var words []string
	var cs []write.Change
	for _, n := range []string{"1", "2"} {
		c := write.Change{Action: "delete", GUID: "v" + n, Word: "DELETE-10" + n,
			Before: write.Voucher{Type: "Sales", Number: n, Date: "2026-04-03"}}
		if err := write.SaveChange(db.DB, &c); err != nil {
			t.Fatal(err)
		}
		ids, words, cs = append(ids, float64(c.ID)), append(words, c.Word), append(cs, c)
	}
	batch := write.BatchWord(cs)
	call := func(confirm string) string {
		s, err := e.changeVoucher(map[string]any{"draft_ids": ids, "confirm": confirm})
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	if s := call(words[0]); !strings.Contains(s, "Not posted") || !strings.Contains(s, batch) {
		t.Fatalf("a missing word must refuse and name the batch word: %q", s)
	}
	if s := call("DELETE-ALL-2-0000"); !strings.Contains(s, "Not posted") {
		t.Fatalf("a wrong batch word must refuse: %q", s)
	}
	// The one batch word confirms every draft.
	if _, err := e.changeVoucher(map[string]any{"draft_ids": ids, "confirm": strings.ToLower(batch)}); err == nil ||
		!strings.Contains(err.Error(), "needs the live company") {
		t.Fatalf("the batch word must confirm every draft: %v", err)
	}
	// All words, any order: confirmed; posting then stops here only because Tally is not connected.
	if _, err := e.changeVoucher(map[string]any{"draft_ids": ids, "confirm": strings.ToLower(words[1] + ", " + words[0])}); err == nil ||
		!strings.Contains(err.Error(), "needs the live company") {
		t.Fatalf("all words must confirm every draft: %v", err)
	}
}

// Many vouchers in one change_voucher call: one preview, each with its own draft and word,
// and the draft_ids line to post them together. A voucher not found is listed, not fatal.
func TestChangeBatchDraft(t *testing.T) {
	e, db := env(t)
	authorise(t, e)
	tx, _ := db.BeginVouchers()
	for _, n := range []string{"7", "8"} {
		tx.Put(tally.Voucher{GUID: "s" + n, Type: "Sales", Number: n, Date: d("2026-06-0" + n),
			Lines: []tally.LedgerLine{{Ledger: "Ram Traders", Amount: -1000}, {Ledger: "Sales", Amount: 1000}}})
	}
	tx.Commit()
	s, err := e.changeVoucher(map[string]any{"action": "delete", "vouchers": []any{
		map[string]any{"type": "Sales", "number": "7"},
		map[string]any{"type": "Sales", "number": "8"},
		map[string]any{"type": "Sales", "number": "99"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(s, "Change draft ") != 2 || !strings.Contains(s, "no. 99): not drafted") || !strings.Contains(s, "draft_ids [") ||
		!strings.Contains(s, "batch word: DELETE-ALL-2-") {
		t.Fatalf("batch preview:\n%s", s)
	}
}
