package write

import (
	"strings"
	"testing"
)

// Failed and unknown drafts stay open and can be posted again; only posted/discarded close.
func TestDraftStatesRetriable(t *testing.T) {
	db, bk := testBook(t)
	v, err := FromArgs(args("payment", "2026-05-01", "", "", [3]any{"rent", 1000.0, nil}, [3]any{"HDFC Bank", nil, "1000"}))
	if err != nil {
		t.Fatal(err)
	}
	if errs, _ := bk.Check(&v); len(errs) > 0 {
		t.Fatal(errs)
	}
	if err := Save(db.DB, &v); err != nil {
		t.Fatal(err)
	}
	for _, st := range []string{"failed", "unknown", "sending"} {
		Mark(db.DB, v.ID, st, "", "why")
		ds, err := Load(db.DB, []int64{v.ID})
		if err != nil || ds[0].Status != st {
			t.Fatalf("%s draft not loadable: %v", st, err)
		}
		p, _ := Pending(db.DB)
		if len(p) != 1 || p[0].Msg != "why" {
			t.Fatalf("%s draft missing from list: %+v", st, p)
		}
	}
	if _, err := Discard(db.DB, []int64{v.ID}); err == nil {
		t.Error("an unknown (sending) draft must not be discarded before a status check")
	}
	Mark(db.DB, v.ID, "posted", "g1", "")
	if _, err := Load(db.DB, []int64{v.ID}); err == nil || !strings.Contains(err.Error(), "already posted") {
		t.Errorf("posted draft must be refused, got %v", err)
	}
	if p, _ := Pending(db.DB); len(p) != 0 {
		t.Errorf("posted draft still listed")
	}
}

// Masked text copied back from an answer is refused, so it never reaches Tally.
func TestMaskedNarrationRefused(t *testing.T) {
	_, bk := testBook(t)
	a := args("payment", "2026-05-01", "", "", [3]any{"rent", 1000.0, nil}, [3]any{"HDFC Bank", nil, "1000"})
	a["narration"] = "GST paid ref XXXXXX4531"
	v, err := FromArgs(a)
	if err != nil {
		t.Fatal(err)
	}
	errs, _ := bk.Check(&v)
	if len(errs) == 0 || !strings.Contains(strings.Join(errs, ";"), "masked") {
		t.Errorf("masked narration accepted: %v", errs)
	}
	if Masked("ref 2072164531") || Masked("XXL shirts 10") {
		t.Error("plain text taken for masked")
	}
}
