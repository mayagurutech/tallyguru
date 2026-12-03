package report

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func TestSeriesPicksOneFirm(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.Exec(`CREATE TABLE vouchers (type TEXT, number TEXT)`)
	for _, r := range [][2]string{{"Sales", "VKG174"}, {"Sales", "VKG/175"}, {"Credit Note", "VKGCN3"}, {"Sales", "VKGN12"}, {"Sales", "MF9"}, {"Payment", "1"}} {
		db.Exec(`INSERT INTO vouchers VALUES (?, ?)`, r[0], r[1])
	}
	count := func(s Series) (n int) {
		cond, args := s.SQL("v", 2)
		db.QueryRow(`SELECT COUNT(*) FROM vouchers v WHERE ?1 = ?1 AND `+cond, append([]any{"x"}, args...)...).Scan(&n)
		return
	}
	if n := count(ParseSeries("VKG")); n != 2 {
		t.Errorf("VKG matched %d, want 2 (VKG174, VKG/175; not VKGN12 or VKGCN3)", n)
	}
	if n := count(ParseSeries("VKG, VKGN, VKGCN")); n != 4 {
		t.Errorf("three prefixes matched %d, want 4", n)
	}
	if n := count(ParseSeries("payment")); n != 1 {
		t.Errorf("type name matched %d, want 1", n)
	}
	if n := count(nil); n != 6 {
		t.Errorf("empty series matched %d, want all 6", n)
	}
}
