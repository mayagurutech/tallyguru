package tools

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mayagurutech/tallyguru/internal/tbcheck"
)

func TestListArg(t *testing.T) {
	dir := t.TempDir()
	arr := filepath.Join(dir, "e.json")
	os.WriteFile(arr, []byte(`[{"a":1},{"a":2}]`), 0o600)
	wrap := filepath.Join(dir, "w.json")
	os.WriteFile(wrap, []byte(`{"entries":[{"a":1}]}`), 0o600)
	csv := filepath.Join(dir, "e.csv")
	os.WriteFile(csv, []byte(`a\n1`), 0o600)

	if l, err := listArg(map[string]any{"entries_file": arr}, "entries", "entries_file"); err != nil || len(l) != 2 {
		t.Errorf("array file: %v %v", l, err)
	}
	if l, err := listArg(map[string]any{"entries_file": wrap}, "entries", "entries_file"); err != nil || len(l) != 1 {
		t.Errorf("wrapped file: %v %v", l, err)
	}
	if _, err := listArg(map[string]any{"entries_file": csv}, "entries", "entries_file"); err == nil {
		t.Error("non-JSON file accepted")
	}
	if _, err := listArg(map[string]any{"entries_file": "e.json"}, "entries", "entries_file"); err == nil {
		t.Error("relative path accepted")
	}
	if _, err := listArg(map[string]any{"entries_file": arr, "entries": []any{}}, "entries", "entries_file"); err == nil {
		t.Error("both inline and file accepted")
	}
	if l, _ := listArg(map[string]any{"entries": []any{map[string]any{}}}, "entries", "entries_file"); len(l) != 1 {
		t.Error("inline entries lost")
	}
}

func TestTrialBalanceGroups(t *testing.T) {
	e, db := env(t)
	authorise(t, e)
	tbcheck.Run(db)
	out, err := e.trialBalance(map[string]any{"groups": []any{"Sundry Debtors", "Sales Accounts"}})
	if err != nil || !strings.Contains(out, `"Sundry Debtors"`) || !strings.Contains(out, `"Sales Accounts"`) {
		t.Fatalf("groups:\n%s %v", out, err)
	}
}

func TestHintOnce(t *testing.T) {
	e := &Env{}
	if e.hint("k", "full", "short") != "full" || e.hint("k", "full", "short") != "short" {
		t.Error("hint not shortened after first use")
	}
}
