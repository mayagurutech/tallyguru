package write

import (
	"strings"
	"testing"
)

func TestChangeXML(t *testing.T) {
	_, bk := testBook(t)
	before := Voucher{Type: "Payment", Base: "Payment", Number: "14", Date: "2026-07-01",
		Lines: []Line{{"Rent", -2500000}, {"HDFC Bank", 2500000}}}
	c, errs, _ := bk.NewChange("delete", before, "g-1", nil)
	if len(errs) > 0 || !strings.HasPrefix(c.Word, "DELETE-") {
		t.Fatal(errs, c.Word)
	}
	if x := ChangeXML("TEST MCP", c); !strings.Contains(x, `<VOUCHER DATE="20260701" TAGNAME="GUID" TAGVALUE="g-1" VCHTYPE="Payment" ACTION="Delete"></VOUCHER>`) {
		t.Error(x)
	}
	after, _ := FromArgs(map[string]any{"type": "Payment", "date": "2026-07-01", "lines": []any{
		map[string]any{"ledger": "Rent", "dr": 26000.0}, map[string]any{"ledger": "HDFC Bank", "cr": 26000.0}}})
	c, errs, _ = bk.NewChange("alter", before, "g-1", &after)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	c.ID = 7
	x := ChangeXML("TEST MCP", c)
	for _, want := range []string{`ACTION="Alter">`, `<AMOUNT>-26000.00</AMOUNT>`, `Altered via Tally MCP by Guru [TMG-7]`} {
		if !strings.Contains(x, want) {
			t.Errorf("missing %s\n%s", want, x)
		}
	}
	if strings.Count(x, "<VOUCHER ") != 1 {
		t.Error("two voucher tags")
	}
	// Sales cannot be altered here (stock lines not in the local books).
	before.Type, before.Base = "Sales", "Sales"
	if _, errs, _ := bk.NewChange("alter", before, "g-1", &after); len(errs) == 0 {
		t.Error("sales alter allowed")
	}
}
