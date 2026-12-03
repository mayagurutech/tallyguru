package tools

import (
	"fmt"
	"strings"
	"time"

	"github.com/mayagurutech/tallyguru/internal/gst"
	"github.com/mayagurutech/tallyguru/internal/report"
	"github.com/mayagurutech/tallyguru/internal/store"
)

func monthName(m string) string {
	t, _ := time.Parse("2006-01", m)
	return t.Format("Jan 2006")
}

// gstSeries returns the vouchers of one GSTIN when the company holds several firms' books.
// gstin + series saves the pairing in the company's local data; gstin alone reads it back.
func gstSeries(db *store.DB, a map[string]any) (gstin string, sr report.Series, err error) {
	gstin = strings.ToUpper(strings.TrimSpace(str(a, "gstin")))
	s := str(a, "series")
	if gstin == "" {
		if s != "" {
			return "", nil, fmt.Errorf("series needs the gstin it belongs to")
		}
		return "", nil, nil
	}
	if p := gst.Problem(gstin); p != "" {
		return "", nil, fmt.Errorf("GSTIN %s: %s", gstin, p)
	}
	if s != "" {
		db.SetMeta("gst_series:"+gstin, s)
	} else if s, _ = db.Meta("gst_series:" + gstin); s == "" {
		return "", nil, fmt.Errorf("no voucher series saved for %s: give series (voucher-number prefixes or voucher types, e.g. VKG, VKGN, VKGCN)", gstin)
	}
	return gstin, report.ParseSeries(s), nil
}

func (e *Env) gst(b *strings.Builder, db *store.DB, p report.Period, a map[string]any) error {
	gstin, sr, err := gstSeries(db, a)
	if err != nil {
		return err
	}
	ms, tagged, err := report.GSTSummary(db.DB, p, sr)
	if err != nil {
		return err
	}
	if tagged == 0 {
		b.WriteString("GST report not ready: no ledger has a GST tax tag. Tag your GST ledgers with mapping_set " +
			"(family tax; tag cgst, sgst, igst or cess when one ledger holds input and output, or cgst input / cgst output and so on when kept apart).\n")
		return nil
	}
	if gstin != "" {
		fmt.Fprintf(b, "GSTIN %s only: vouchers %s\n", gstin, strings.Join(sr, ", "))
	}
	fmt.Fprintf(b, "%s, GST from the books, %s\nMonth | Output tax | Input credit | RCM payable | Net payable | Set-off/paid\n", db.Label.Company, p.Label())
	var t report.GSTMonth
	for _, m := range ms {
		fmt.Fprintf(b, "%s | %s | %s | %s | %s | %s\n", monthName(m.Month), bracket(m.Output), bracket(m.Input), bracket(m.RCM), bracket(m.Net()), bracket(m.Settled))
		t.Output, t.Input, t.RCM, t.Settled = t.Output+m.Output, t.Input+m.Input, t.RCM+m.RCM, t.Settled+m.Settled
	}
	fmt.Fprintf(b, "Total | %s | %s | %s | %s | %s\n", bracket(t.Output), bracket(t.Input), bracket(t.RCM), bracket(t.Net()), bracket(t.Settled))
	b.WriteString("Note: books only; output and input are from vouchers that book tax (credit notes reduce output). " +
		"Set-off journals and challans are shown apart. Compare with GSTR-1/3B/2B in the GST reco module.\n")
	return nil
}

func (e *Env) tds(b *strings.Builder, db *store.DB, p report.Period) error {
	ls, ms, err := report.TDSSummary(db.DB, p)
	if err != nil {
		return err
	}
	if len(ls) == 0 {
		b.WriteString("No ledger is tagged 'tds payable' in the ledger mapping.\n")
		return nil
	}
	fmt.Fprintf(b, "%s, TDS from the books, %s\nMonth | Deducted | Deposited\n", db.Label.Company, p.Label())
	for _, m := range ms {
		fmt.Fprintf(b, "%s | %s | %s\n", monthName(m.Month), amt(m.Deducted), amt(m.Deposited))
	}
	b.WriteString("TDS ledger | Deducted | Deposited | Payable at end\n")
	var d, dep, c int64
	for _, l := range ls {
		fmt.Fprintf(b, "%s | %s | %s | %s\n", l.Ledger, amt(l.Deducted), amt(l.Deposited), bracket(l.Closing))
		d, dep, c = d+l.Deducted, dep+l.Deposited, c+l.Closing
	}
	fmt.Fprintf(b, "Total | %s | %s | %s\n", amt(d), amt(dep), bracket(c))
	b.WriteString("Note: books only. Late deposit, missing deduction and 26Q/26AS matching are checked in the TDS reco module.\n")
	return nil
}
