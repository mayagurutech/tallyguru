package main

import (
	"strings"
	"testing"
)

func TestSeedBalanced(t *testing.T) {
	if err := CheckBalanced(Vouchers()); err != nil {
		t.Fatal(err)
	}
	var open int64
	for _, l := range Ledgers() {
		open += l.Opening
	}
	if open != 0 {
		t.Fatalf("openings differ by %d", open)
	}
}

func TestSeedOnlyTestCompany(t *testing.T) {
	for _, x := range []string{MastersXML(Ledgers()), VouchersXML(Vouchers())} {
		if strings.Count(x, "<SVCURRENTCOMPANY>TEST MCP</SVCURRENTCOMPANY>") != 1 {
			t.Fatal("import must target exactly TEST MCP")
		}
	}
}

func TestVoucherXML(t *testing.T) {
	x := VouchersXML(Vouchers()[:1])
	for _, w := range []string{"<DATE>20260403</DATE>", "<LEDGERNAME>Ram Traders</LEDGERNAME><ISDEEMEDPOSITIVE>Yes</ISDEEMEDPOSITIVE><AMOUNT>-11800.00</AMOUNT>",
		"<AMOUNT>900.00</AMOUNT>", "Posted via Tally MCP by Guru", "Accounting Voucher View"} {
		if !strings.Contains(x, w) {
			t.Errorf("missing %q", w)
		}
	}
	if !strings.Contains(MastersXML(Ledgers()), "Duties &amp; Taxes") {
		t.Error("ampersand not escaped")
	}
}

func TestParseResult(t *testing.T) {
	r, err := ParseResult(strings.NewReader(`<RESPONSE><CREATED>3</CREATED><ALTERED>0</ALTERED><ERRORS>1</ERRORS><LINEERROR>Ledger 'X' does not exist!</LINEERROR></RESPONSE>`))
	if err != nil || r.Created != 3 || r.Errors != 1 || len(r.LineErrors) != 1 {
		t.Fatalf("bad result %+v %v", r, err)
	}
}
