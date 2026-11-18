package tools

import (
	"strings"
	"testing"

	"github.com/mayagurutech/tallyguru/internal/report"
	"github.com/mayagurutech/tallyguru/internal/tally"
	"github.com/mayagurutech/tallyguru/internal/tbcheck"
)

func TestSnapshotHasNoPartyNames(t *testing.T) {
	e, db := env(t)
	// A personal lender and a party with a PAN-like number in its name.
	db.ReplaceLedgers([]tally.Ledger{
		{Name: "Cash", GUID: "1", Parent: "Cash-in-Hand", Closing: -50000},
		{Name: "Ram Traders", GUID: "2", Parent: "Sundry Debtors", Closing: -118000},
		{Name: "Sales", GUID: "3", Parent: "Sales Accounts", Closing: 168000},
		{Name: "Loan from Mayank Agarwal", GUID: "4", Parent: "Unsecured Loans", Opening: 200000, Closing: 200000},
		{Name: "Capital", GUID: "5", Parent: "Capital Account", Opening: -200000, Closing: -200000},
	})
	db.ReplaceGroups([]tally.Group{{Name: "Sundry Debtors"}, {Name: "Cash-in-Hand"}, {Name: "Sales Accounts", IsRevenue: true},
		{Name: "Unsecured Loans"}, {Name: "Capital Account"}})
	db.RebuildSummaries()
	tbcheck.Run(db)
	p, _ := report.ParsePeriod("2026-27", "", "", "2026-04", "2026-05")
	sheets, err := e.snapshotSheets(db, p)
	if err != nil {
		t.Fatal(err)
	}
	var all strings.Builder
	for _, s := range sheets {
		for _, r := range s.Rows {
			all.WriteString(strings.Join(r, " | ") + "\n")
		}
	}
	txt := all.String()
	for _, bad := range []string{"Ram Traders", "Mayank", "Agarwal"} {
		if strings.Contains(txt, bad) {
			t.Errorf("snapshot contains %q:\n%s", bad, txt)
		}
	}
	for _, want := range []string{"Receivables", "Ratios"} {
		if !strings.Contains(txt, want) && !hasSheet(sheets, want) {
			t.Errorf("snapshot missing %q", want)
		}
	}
	red, _ := newRedactor(db)
	if got := red.clean("Current assets"); got != "Current assets" {
		t.Errorf("redactor changed a heading: %q", got)
	}
	if got := red.clean("Loan from Mayank Agarwal 2,000.00"); strings.Contains(got, "Mayank") {
		t.Errorf("not redacted: %q", got)
	}
}

func hasSheet(ss []snapSheet, n string) bool {
	for _, s := range ss {
		if s.Name == n {
			return true
		}
	}
	return false
}
