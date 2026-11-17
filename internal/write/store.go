package write

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Save stores a new draft and sets its ID.
func Save(db *sql.DB, v *Voucher) error {
	if _, err := db.Exec(Schema); err != nil {
		return err
	}
	res, err := db.Exec(`INSERT INTO drafts(created, kind, body, status) VALUES(?, 'voucher', '{}', 'draft')`, time.Now().Format(time.RFC3339))
	if err != nil {
		return err
	}
	v.ID, _ = res.LastInsertId()
	b, _ := json.Marshal(v)
	_, err = db.Exec(`UPDATE drafts SET body=? WHERE id=?`, string(b), v.ID)
	return err
}

// Load returns drafts by ID that are still waiting to be posted.
func Load(db *sql.DB, ids []int64) ([]Voucher, error) {
	db.Exec(Schema)
	var out []Voucher
	for _, id := range ids {
		var body, status string
		if err := db.QueryRow(`SELECT body, status FROM drafts WHERE id=?`, id).Scan(&body, &status); err != nil {
			return nil, fmt.Errorf("draft %d not found", id)
		}
		if status != "draft" {
			return nil, fmt.Errorf("draft %d is already %s", id, status)
		}
		var v Voucher
		if err := json.Unmarshal([]byte(body), &v); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

// Pending lists drafts waiting to be posted.
func Pending(db *sql.DB) ([]Voucher, error) {
	db.Exec(Schema)
	rows, err := db.Query(`SELECT body FROM drafts WHERE status='draft' ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Voucher
	for rows.Next() {
		var body string
		rows.Scan(&body)
		var v Voucher
		if json.Unmarshal([]byte(body), &v) == nil {
			out = append(out, v)
		}
	}
	return out, rows.Err()
}

// Mark sets a draft's status (posted, failed, discarded) with the Tally GUID or message.
func Mark(db *sql.DB, id int64, status, guid, msg string) error {
	_, err := db.Exec(`UPDATE drafts SET status=?, guid=?, message=? WHERE id=?`, status, guid, msg, id)
	return err
}

// FindPosted looks up the vouchers carrying each draft's marker after a sync.
func FindPosted(db *sql.DB, vs []Voucher) map[int64]string {
	out := map[int64]string{}
	for _, v := range vs {
		var g string
		if db.QueryRow(`SELECT guid FROM vouchers WHERE narration LIKE ? LIMIT 1`, "%"+Marker(v.ID)+"%").Scan(&g) == nil {
			out[v.ID] = g
		}
	}
	return out
}

// Log appends one line per write to writes.jsonl in the company folder.
func Log(dir string, entry map[string]any) error {
	entry["time"] = time.Now().Format(time.RFC3339)
	b, _ := json.Marshal(entry)
	f, err := os.OpenFile(filepath.Join(dir, "writes.jsonl"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write(append(b, '\n'))
	return err
}

// IDs parses "3, 4, 7-9" or a JSON array into draft IDs.
func IDs(v any) ([]int64, error) {
	var out []int64
	add := func(s string) error {
		s = strings.TrimSpace(s)
		if s == "" {
			return nil
		}
		var a, b int64
		if n, _ := fmt.Sscanf(s, "%d-%d", &a, &b); n == 2 && b >= a && b-a < 500 {
			for i := a; i <= b; i++ {
				out = append(out, i)
			}
			return nil
		}
		if _, err := fmt.Sscan(s, &a); err != nil {
			return fmt.Errorf("draft id %q", s)
		}
		out = append(out, a)
		return nil
	}
	switch x := v.(type) {
	case []any:
		for _, y := range x {
			if err := add(fmt.Sprint(y)); err != nil {
				return nil, err
			}
		}
	case string:
		for _, s := range strings.Split(x, ",") {
			if err := add(s); err != nil {
				return nil, err
			}
		}
	case float64:
		out = append(out, int64(x))
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("give draft ids, e.g. \"3, 4, 7-9\"")
	}
	return out, nil
}
