package tally

import (
	"context"
	"io"
	"regexp"
	"time"
)

var stockNameRe = regexp.MustCompile(`<STOCKITEMNAME[^>]*>\s*[^<\s][^<]*</STOCKITEMNAME>`)

// StockLines asks Tally how many stock-item lines one voucher holds (by GUID, on its date).
// The local books keep no inventory lines, so this decides whether a voucher can be altered
// here without dropping items. One small request: a single day, a single voucher.
func StockLines(ctx context.Context, c *Client, company, guid string, date time.Time) (int, error) {
	req := CollectionRequest{ID: "GuruVchStock", Type: "Voucher", Company: company, From: date, To: date,
		Fetch:   []string{"GUID", "AllInventoryEntries.StockItemName", "InventoryEntries.StockItemName"},
		Filters: []string{`$GUID = "` + guid + `"`}}
	n := 0
	err := c.Do(ctx, req.Build(), func(r io.Reader) error {
		b, err := io.ReadAll(io.LimitReader(r, 4<<20)) // one voucher: small
		if err != nil {
			return err
		}
		n = len(stockNameRe.FindAll(b, -1))
		return nil
	})
	return n, err
}
