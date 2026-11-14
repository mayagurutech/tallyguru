package main

import (
	"fmt"
	"strings"
	"time"
)

func d(y, m, day int) time.Time { return time.Date(y, time.Month(m), day, 0, 0, 0, 0, time.UTC) }

func esc(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;").Replace(s)
}

// Ledger is a test ledger. Opening uses Tally's sign: negative = debit.
type Ledger struct {
	Name, Parent string
	Opening      int64 // rupees
}

// Ledgers returns the test chart of accounts. Openings net to zero.
func Ledgers() []Ledger {
	return []Ledger{
		{"HDFC Bank", "Bank Accounts", -500000},
		{"Capital Account - Owner", "Capital Account", 500000},
		{"Ram Traders", "Sundry Debtors", 0},
		{"Shyam Enterprises", "Sundry Debtors", 0},
		{"Gupta Suppliers", "Sundry Creditors", 0},
		{"Mehta Steel", "Sundry Creditors", 0},
		{"Sales 18%", "Sales Accounts", 0},
		{"Purchase 18%", "Purchase Accounts", 0},
		{"Output CGST", "Duties & Taxes", 0},
		{"Output SGST", "Duties & Taxes", 0},
		{"Output IGST", "Duties & Taxes", 0},
		{"Input CGST", "Duties & Taxes", 0},
		{"Input SGST", "Duties & Taxes", 0},
		{"Rent", "Indirect Expenses", 0},
		{"Professional Fees", "Indirect Expenses", 0},
		{"Salary", "Indirect Expenses", 0},
		{"Office Expenses", "Indirect Expenses", 0},
	}
}

// Line: Amount in rupees, Tally sign (negative = debit).
type Line struct {
	Ledger string
	Amount float64
}

// Vch is a test voucher.
type Vch struct {
	Type, Number, Party, Narration string
	Date                           time.Time
	Lines                          []Line
}

// Vouchers builds a fixed, repeatable set across April-June 2026.
func Vouchers() []Vch {
	var out []Vch
	n := map[string]int{}
	num := func(t string) string { n[t]++; return fmt.Sprintf("TMCP/%s/%03d", strings.ToUpper(t[:2]), n[t]) }
	add := func(t string, dt time.Time, party, narr string, lines ...Line) {
		out = append(out, Vch{t, num(t), party, narr, dt, lines})
	}
	for m := 4; m <= 6; m++ {
		k := float64(m - 3) // 1,2,3 so months differ
		// Intra-state sale: CGST+SGST
		b := 10000 * k
		add("Sales", d(2026, m, 3), "Ram Traders", "Sale of goods",
			Line{"Ram Traders", -b * 1.18}, Line{"Sales 18%", b}, Line{"Output CGST", b * .09}, Line{"Output SGST", b * .09})
		// Inter-state sale: IGST
		b = 25000 * k
		add("Sales", d(2026, m, 8), "Shyam Enterprises", "Inter-state sale",
			Line{"Shyam Enterprises", -b * 1.18}, Line{"Sales 18%", b}, Line{"Output IGST", b * .18})
		// Purchases
		b = 8000 * k
		add("Purchase", d(2026, m, 5), "Gupta Suppliers", "Purchase of goods",
			Line{"Purchase 18%", -b}, Line{"Input CGST", -b * .09}, Line{"Input SGST", -b * .09}, Line{"Gupta Suppliers", b * 1.18})
		b = 12000 * k
		add("Purchase", d(2026, m, 12), "Mehta Steel", "Steel purchase",
			Line{"Purchase 18%", -b}, Line{"Input CGST", -b * .09}, Line{"Input SGST", -b * .09}, Line{"Mehta Steel", b * 1.18})
		// Receipts and payments
		add("Receipt", d(2026, m, 15), "Ram Traders", "Received against bill",
			Line{"HDFC Bank", -10000 * k}, Line{"Ram Traders", 10000 * k})
		add("Receipt", d(2026, m, 18), "Shyam Enterprises", "Received against bill",
			Line{"HDFC Bank", -20000 * k}, Line{"Shyam Enterprises", 20000 * k})
		add("Payment", d(2026, m, 10), "Gupta Suppliers", "Paid supplier",
			Line{"Gupta Suppliers", -9440 * k}, Line{"HDFC Bank", 9440 * k})
		add("Payment", d(2026, m, 1), "", "Office rent",
			Line{"Rent", -25000}, Line{"HDFC Bank", 25000})
		add("Payment", d(2026, m, 30), "", "Salary for the month",
			Line{"Salary", -40000}, Line{"HDFC Bank", 40000})
		add("Payment", d(2026, m, 20), "", "Stationery (cash)",
			Line{"Office Expenses", -1500 * k}, Line{"Cash", 1500 * k})
		// Contra: cash withdrawal
		add("Contra", d(2026, m, 2), "", "Cash withdrawn",
			Line{"Cash", -5000}, Line{"HDFC Bank", 5000})
		// Journal: professional fees provision
		add("Journal", d(2026, m, 28), "", "CA fees provision",
			Line{"Professional Fees", -15000}, Line{"Mehta Steel", 15000})
	}
	// A few edge cases useful for later audit checks:
	add("Payment", d(2026, 6, 22), "", "Cash payment above 10,000 (test 40A(3))",
		Line{"Office Expenses", -12000}, Line{"Cash", 12000})
	add("Journal", d(2026, 6, 28), "", "Round-sum entry on a Sunday",
		Line{"Office Expenses", -50000}, Line{"Capital Account - Owner", 50000})
	return out
}

// CheckBalanced makes sure every voucher's lines sum to zero (to the paisa).
func CheckBalanced(vs []Vch) error {
	for _, v := range vs {
		var s int64
		for _, l := range v.Lines {
			s += paise(l.Amount)
		}
		if s != 0 {
			return fmt.Errorf("voucher %s not balanced by %d paise", v.Number, s)
		}
	}
	return nil
}

func paise(r float64) int64 {
	if r < 0 {
		return int64(r*100 - 0.5)
	}
	return int64(r*100 + 0.5)
}

func amt(r float64) string {
	p := paise(r)
	sign := ""
	if p < 0 {
		sign, p = "-", -p
	}
	return fmt.Sprintf("%s%d.%02d", sign, p/100, p%100)
}

func envelope(report, data string) string {
	return "<ENVELOPE><HEADER><TALLYREQUEST>Import Data</TALLYREQUEST></HEADER><BODY><IMPORTDATA>" +
		"<REQUESTDESC><REPORTNAME>" + report + "</REPORTNAME><STATICVARIABLES><SVCURRENTCOMPANY>" +
		esc(company) + "</SVCURRENTCOMPANY></STATICVARIABLES></REQUESTDESC><REQUESTDATA>" + data +
		"</REQUESTDATA></IMPORTDATA></BODY></ENVELOPE>"
}

// MastersXML builds the ledger import.
func MastersXML(ls []Ledger) string {
	var b strings.Builder
	for _, l := range ls {
		fmt.Fprintf(&b, `<TALLYMESSAGE><LEDGER NAME="%s" ACTION="Create"><NAME.LIST><NAME>%s</NAME></NAME.LIST>`+
			`<PARENT>%s</PARENT><OPENINGBALANCE>%s</OPENINGBALANCE><ISDEEMEDPOSITIVE>%s</ISDEEMEDPOSITIVE></LEDGER></TALLYMESSAGE>`,
			esc(l.Name), esc(l.Name), esc(l.Parent), amt(float64(l.Opening)), yn(l.Opening < 0))
	}
	return envelope("All Masters", b.String())
}

func yn(b bool) string {
	if b {
		return "Yes"
	}
	return "No"
}

// VouchersXML builds a voucher import batch (accounting voucher view).
func VouchersXML(vs []Vch) string {
	var b strings.Builder
	for _, v := range vs {
		fmt.Fprintf(&b, `<TALLYMESSAGE><VOUCHER VCHTYPE="%s" ACTION="Create" OBJVIEW="Accounting Voucher View">`+
			`<DATE>%s</DATE><EFFECTIVEDATE>%s</EFFECTIVEDATE><VOUCHERTYPENAME>%s</VOUCHERTYPENAME><VOUCHERNUMBER>%s</VOUCHERNUMBER>`+
			`<PERSISTEDVIEW>Accounting Voucher View</PERSISTEDVIEW><NARRATION>%s. %s</NARRATION>`,
			esc(v.Type), v.Date.Format("20060102"), v.Date.Format("20060102"), esc(v.Type), esc(v.Number), esc(v.Narration), remark)
		if v.Party != "" {
			fmt.Fprintf(&b, "<PARTYLEDGERNAME>%s</PARTYLEDGERNAME>", esc(v.Party))
		}
		for _, l := range v.Lines {
			fmt.Fprintf(&b, "<ALLLEDGERENTRIES.LIST><LEDGERNAME>%s</LEDGERNAME><ISDEEMEDPOSITIVE>%s</ISDEEMEDPOSITIVE>"+
				"<AMOUNT>%s</AMOUNT></ALLLEDGERENTRIES.LIST>", esc(l.Ledger), yn(l.Amount < 0), amt(l.Amount))
		}
		b.WriteString("</VOUCHER></TALLYMESSAGE>")
	}
	return envelope("Vouchers", b.String())
}
