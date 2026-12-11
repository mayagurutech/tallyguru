package tools

import (
	"strings"
	"testing"
	"time"

	"github.com/mayagurutech/tallyguru/internal/config"
)

// Posting to a company other than TEST MCP needs ALLOW WRITES typed by the user in the AI app,
// once per company.
func TestAllowPost(t *testing.T) {
	t.Setenv("ALLOW_LIVE_WRITES", "")
	t.Cleanup(func() { config.SetLiveWrites(nil) })
	e := &Env{Root: t.TempDir(), Cfg: config.Default(), Now: time.Now}

	if err := e.allowPost("TEST MCP", ""); err != nil {
		t.Fatalf("TEST MCP is always open: %v", err)
	}
	if err := e.allowPost("Client Co", ""); err == nil || !strings.Contains(err.Error(), config.LiveWord) {
		t.Fatalf("must refuse and say what to type: %v", err)
	}
	if e.allowPost("Client Co", "yes") == nil {
		t.Fatal("a different word must refuse")
	}
	if c, _ := config.Load(e.Root); len(c.LiveWrites) != 0 {
		t.Fatalf("nothing may be saved: %v", c.LiveWrites)
	}
	if err := e.allowPost("Client Co", " allow writes "); err != nil {
		t.Fatal(err)
	}
	if err := e.allowPost("Client Co", ""); err != nil {
		t.Fatalf("remembered: %v", err)
	}
	if c, _ := config.Load(e.Root); len(c.LiveWrites) != 1 {
		t.Fatalf("not saved: %v", c.LiveWrites)
	}
	if e.allowPost("Other Co", "") == nil {
		t.Fatal("each company is allowed on its own")
	}
}
