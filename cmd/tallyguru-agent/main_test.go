package main

import (
	"testing"
	"time"
)

func TestDueNotice(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		name          string
		since, notice time.Time
		want          bool
	}{
		{"not waiting", time.Time{}, time.Time{}, false},
		{"waiting under a day", now.Add(-23 * time.Hour), time.Time{}, false},
		{"waiting a day, never told", now.Add(-24 * time.Hour), time.Time{}, true},
		{"told recently", now.Add(-48 * time.Hour), now.Add(-2 * time.Hour), false},
		{"told a day ago", now.Add(-72 * time.Hour), now.Add(-25 * time.Hour), true},
	}
	for _, c := range cases {
		if got := dueNotice(c.since, c.notice, now); got != c.want {
			t.Errorf("%s: got %v", c.name, got)
		}
	}
}
