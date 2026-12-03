package write

import (
	"strings"
	"testing"
)

// A GST payment journal (tax ledgers against bank, no sales or expense line) gets no rate or
// CGST=SGST warning: the portal pays unevenly across heads (field report item 10).
func TestGSTPaymentNoFalseWarnings(t *testing.T) {
	_, bk := testBook(t)
	var cg, sg, bank string
	for n, x := range bk.ledgers {
		switch {
		case strings.HasPrefix(x.tax, "cgst") && cg == "":
			cg = n
		case strings.HasPrefix(x.tax, "sgst") && sg == "":
			sg = n
		case x.bank && bank == "":
			bank = n
		}
	}
	if cg == "" || sg == "" || bank == "" {
		t.Skip("test book has no CGST/SGST/bank ledgers")
	}
	v := Voucher{Type: "Journal", Base: "Journal", Date: "2026-05-01",
		Lines: []Line{{Ledger: sg, Amount: -209600}, {Ledger: bank, Amount: 209600}}}
	for _, w := range bk.gstWarnings(&v) {
		t.Errorf("unexpected warning on a GST payment: %s", w)
	}
	_ = cg
}
