package tools

import (
	"strings"
	"testing"
	"time"
)

func TestBgPostHandsOverSlowCalls(t *testing.T) {
	old := postWait
	postWait = 50 * time.Millisecond
	defer func() { postWait = old }()
	var b bgPost
	if s, _ := b.run("quick", func() (string, error) { return "done", nil }); s != "done" {
		t.Fatalf("quick call: %q", s)
	}
	release := make(chan struct{})
	s, _ := b.run("posting drafts 7", func() (string, error) { <-release; return "Vouchers posted 1 of 1.", nil })
	if !strings.Contains(s, "carries on in the background") {
		t.Fatalf("slow call not handed over: %q", s)
	}
	if s, _ := b.run("posting drafts 7", func() (string, error) { return "twice", nil }); !strings.Contains(s, "Still working") {
		t.Fatalf("second post while one runs must wait: %q", s)
	}
	close(release)
	time.Sleep(50 * time.Millisecond)
	if r := b.take(); !strings.Contains(r, "Vouchers posted 1 of 1.") {
		t.Fatalf("background result not kept: %q", r)
	}
	if r := b.take(); r != "" {
		t.Fatalf("result shown twice: %q", r)
	}
}
