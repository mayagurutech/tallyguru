package tools

import (
	"strings"
	"testing"

	"github.com/mayagurutech/tallyguru/internal/tally"
)

func TestMappingFlow(t *testing.T) {
	e, db := env(t)
	authorise(t, e)
	db.ReplaceGroups([]tally.Group{{Name: "Current Assets"}, {Name: "Sundry Debtors", Parent: "Current Assets"},
		{Name: "Cash-in-Hand", Parent: "Current Assets"}, {Name: "Sales Accounts"}, {Name: "Indirect Expenses"}})
	db.ReplaceLedgers([]tally.Ledger{
		{Name: "Cash", GUID: "1", Parent: "Cash-in-Hand"},
		{Name: "Ram Traders", GUID: "2", Parent: "Sundry Debtors"},
		{Name: "Sales", GUID: "3", Parent: "Sales Accounts"},
		{Name: "Office Rent", GUID: "4", Parent: "Indirect Expenses"},
		{Name: "Misc Charges", GUID: "5", Parent: "Indirect Expenses"},
	})
	st, err := e.mappingStatus(map[string]any{})
	if err != nil || !strings.Contains(st, "pending") {
		t.Fatalf("status:\n%s %v", st, err)
	}
	rv, _ := e.mappingReview(map[string]any{})
	if !strings.HasPrefix(strings.SplitN(rv, "\n", 3)[2], "Misc Charges") || strings.Contains(rv, "Ram Traders | Sundry Debtors | flag | debtor | high") == false {
		t.Fatalf("review order/content:\n%s", rv)
	}
	if _, err := e.mappingSet(map[string]any{"family": "tds", "tag": "194Z", "ledgers": []any{"Misc Charges"}}); err == nil {
		t.Fatal("invalid tag accepted")
	}
	out, _ := e.mappingSet(map[string]any{"family": "tds", "tag": "194c contractor", "ledgers": []any{"misc charges", "Cash"}})
	if !strings.Contains(out, "for 1 ledger") || !strings.Contains(out, "Cash") {
		t.Fatalf("set: %s", out)
	}
	e.mappingSet(map[string]any{"accept": "low"})
	if st, _ = e.mappingStatus(map[string]any{}); !strings.Contains(st, "Fully mapped") {
		t.Fatalf("after accept:\n%s", st)
	}
	// Rename keeps the confirmed tag; a new ledger shows as pending.
	db.ReplaceLedgers([]tally.Ledger{
		{Name: "Cash", GUID: "1", Parent: "Cash-in-Hand"}, {Name: "Ram Traders", GUID: "2", Parent: "Sundry Debtors"},
		{Name: "Sales", GUID: "3", Parent: "Sales Accounts"}, {Name: "Office Rent", GUID: "4", Parent: "Indirect Expenses"},
		{Name: "Sundry Charges", GUID: "5", Parent: "Indirect Expenses"}, {Name: "Audit Fees", GUID: "6", Parent: "Indirect Expenses"},
	})
	rv, _ = e.mappingReview(map[string]any{"family": "tds"})
	if strings.Contains(rv, "Sundry Charges") || !strings.Contains(rv, "Audit Fees") {
		t.Fatalf("after rename/new:\n%s", rv)
	}
	rs, _ := db.MapRows("tds", false)
	for _, r := range rs {
		if r.Name == "Sundry Charges" && r.Tag != "194C contractor" {
			t.Errorf("renamed ledger lost its tag: %+v", r)
		}
	}
	// Privacy mode: party shown as a code, and can be set by code.
	e.Cfg.PrivacyMode = true
	db.ReplaceLedgers([]tally.Ledger{{Name: "Shah & Sons", GUID: "7", Parent: "Sundry Debtors"}})
	rv, _ = e.mappingReview(map[string]any{"family": "flag"})
	if strings.Contains(rv, "Shah") {
		t.Fatalf("privacy leak:\n%s", rv)
	}
}
