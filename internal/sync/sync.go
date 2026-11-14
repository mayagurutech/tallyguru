// Package sync copies a company's books from TallyPrime into the local store, month by
// month (or week by week), fetching only what changed since the last sync.
package sync

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/mayagurutech/tallyguru/internal/metrics"
	"github.com/mayagurutech/tallyguru/internal/store"
	"github.com/mayagurutech/tallyguru/internal/tally"
)

// Options control a sync run.
type Options struct {
	From, To time.Time // period; zero From = company's books-from date, zero To = today
	Weekly   bool      // weekly chunks for large companies
	Progress func(string)
}

// Stats summarise a run.
type Stats struct {
	Chunks, Requests, Fetched, Deleted, Ledgers int
	Duration                                    time.Duration
	PeakRSSMB                                   float64
}

func (s Stats) String() string {
	return fmt.Sprintf("%d chunks, %d Tally requests, %d vouchers fetched, %d deleted, %d ledgers, %s, peak RAM %.1f MB",
		s.Chunks, s.Requests, s.Fetched, s.Deleted, s.Ledgers, s.Duration.Round(time.Millisecond), s.PeakRSSMB)
}

// Engine runs syncs for one company.
type Engine struct {
	C  *tally.Client
	DB *store.DB
}

// Run performs one sync.
func (e *Engine) Run(ctx context.Context, o Options) (Stats, error) {
	start := time.Now()
	var st Stats
	say := func(f string, a ...any) {
		if o.Progress != nil {
			o.Progress(fmt.Sprintf(f, a...))
		}
	}
	company := e.DB.Label.Company

	// 1. Ledgers: always the full list (few fields, small), so deletions are caught.
	var ls []tally.Ledger
	st.Requests++
	if err := e.C.Do(ctx, tally.LedgerRequest(company, 0).Build(), func(r io.Reader) error {
		return tally.ParseLedgers(r, func(l tally.Ledger) error { ls = append(ls, l); return nil })
	}); err != nil {
		return st, fmt.Errorf("ledgers: %w", err)
	}
	if err := e.DB.ReplaceLedgers(ls); err != nil {
		return st, err
	}
	st.Ledgers = len(ls)
	say("ledgers: %d", len(ls))

	// 1b. Groups, voucher types and stock items: small masters, always full.
	var gs []tally.Group
	var vts []tally.VoucherType
	var sis []tally.StockItem
	for _, m := range []struct {
		req   tally.CollectionRequest
		parse func(io.Reader) error
	}{
		{tally.GroupRequest(company), func(r io.Reader) error {
			return tally.ParseGroups(r, func(g tally.Group) error { gs = append(gs, g); return nil })
		}},
		{tally.VoucherTypeRequest(company), func(r io.Reader) error {
			return tally.ParseVoucherTypes(r, func(v tally.VoucherType) error { vts = append(vts, v); return nil })
		}},
		{tally.StockItemRequest(company), func(r io.Reader) error {
			return tally.ParseStockItems(r, func(s tally.StockItem) error { sis = append(sis, s); return nil })
		}},
	} {
		st.Requests++
		if err := e.C.Do(ctx, m.req.Build(), m.parse); err != nil {
			return st, fmt.Errorf("%s: %w", m.req.ID, err)
		}
	}
	if err := e.DB.ReplaceGroups(gs); err != nil {
		return st, err
	}
	if err := e.DB.ReplaceVoucherTypes(vts); err != nil {
		return st, err
	}
	if err := e.DB.ReplaceStockItems(sis); err != nil {
		return st, err
	}
	say("groups: %d, voucher types: %d, stock items: %d", len(gs), len(vts), len(sis))

	// 2. Vouchers, one chunk at a time.
	if o.To.IsZero() {
		o.To = time.Now()
	}
	if o.From.IsZero() {
		bf, _ := e.DB.Meta("books_from")
		t, err := time.Parse(time.DateOnly, bf)
		if err != nil {
			return st, fmt.Errorf("books-from date unknown; pass a From date")
		}
		o.From = t
	}
	for _, p := range tally.Chunks(o.From, o.To, o.Weekly) {
		if err := ctx.Err(); err != nil {
			return st, err
		}
		f, d, n, err := e.chunk(ctx, company, p)
		st.Requests += n
		if err != nil {
			return st, fmt.Errorf("%s to %s: %w", p.From.Format(time.DateOnly), p.To.Format(time.DateOnly), err)
		}
		st.Chunks++
		st.Fetched += f
		st.Deleted += d
		_, peak := metrics.RSS()
		say("%s: %d fetched, %d deleted (RAM peak %.1f MB)", p.From.Format("Jan 2006")+weekSuffix(o.Weekly, p), f, d, peak)
	}
	t0 := time.Now()
	if err := e.DB.RebuildSummaries(); err != nil {
		return st, fmt.Errorf("summaries: %w", err)
	}
	say("summaries rebuilt in %s", time.Since(t0).Round(time.Millisecond))
	st.Duration = time.Since(start)
	_, st.PeakRSSMB = metrics.RSS()
	e.DB.SetMeta("last_sync", time.Now().Format(time.RFC3339))
	return st, nil
}

func weekSuffix(w bool, p tally.Period) string {
	if !w {
		return ""
	}
	return " wk " + p.From.Format("02")
}

// chunk syncs one period: light ID list first, then full detail only for new/changed.
func (e *Engine) chunk(ctx context.Context, company string, p tally.Period) (fetched, deleted, requests int, err error) {
	// Tally's view of the period.
	remote := map[string]int64{}
	requests++
	if err = e.C.Do(ctx, tally.VoucherIDsRequest(company, p.From, p.To).Build(), func(r io.Reader) error {
		return tally.ParseVouchers(r, func(v tally.Voucher) error { remote[v.GUID] = v.AlterID; return nil })
	}); err != nil {
		return
	}
	// Our view of the same period.
	local := map[string]int64{}
	rows, err := e.DB.Query(`SELECT guid, alter_id FROM vouchers WHERE date BETWEEN ? AND ?`,
		p.From.Format(time.DateOnly), p.To.Format(time.DateOnly))
	if err != nil {
		return
	}
	for rows.Next() {
		var g string
		var a int64
		rows.Scan(&g, &a)
		local[g] = a
	}
	rows.Close()

	var minChanged int64 = -1
	for g, a := range remote {
		if la, ok := local[g]; !ok || la != a {
			if minChanged < 0 || a < minChanged {
				minChanged = a
			}
		}
	}

	tx, err := e.DB.BeginVouchers()
	if err != nil {
		return
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()
	// Deleted in Tally (or moved out of this period: re-fetched by its new period).
	for g := range local {
		if _, ok := remote[g]; !ok {
			if err = tx.Delete(g); err != nil {
				return
			}
			deleted++
		}
	}
	if minChanged >= 0 {
		requests++
		err = e.C.Do(ctx, tally.VoucherRequest(company, p.From, p.To, minChanged-1).Build(), func(r io.Reader) error {
			return tally.ParseVouchers(r, func(v tally.Voucher) error {
				if la, ok := local[v.GUID]; ok && la == v.AlterID {
					return nil // unchanged
				}
				return tx.Put(v)
			})
		})
		if err != nil {
			return
		}
	}
	fetched = tx.N
	err = tx.Commit()
	return
}

// SetBooksFrom records the company's books-from date (from the company list).
func SetBooksFrom(db *store.DB, t time.Time) error {
	return db.SetMeta("books_from", t.Format(time.DateOnly))
}
