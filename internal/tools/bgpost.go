package tools

import (
	"fmt"
	"sync"
	"time"
)

// postWait is how long a post or status call answers in the foreground. Longer runs (big
// batches, a slow refresh) carry on in the background, so the AI app's own tool timeout never
// cuts the call (which looked like the server dropping and reconnecting: field report item 14).
var postWait = 45 * time.Second

type bgPost struct {
	mu      sync.Mutex
	running string // what is running, "" when idle
	since   time.Time
	result  string // last finished background result, shown once
}

// run calls f, waiting up to postWait. If f takes longer, it keeps running and its answer is
// kept for the next drafts call.
func (b *bgPost) run(what string, f func() (string, error)) (string, error) {
	b.mu.Lock()
	if b.running != "" {
		r := b.running
		b.mu.Unlock()
		return fmt.Sprintf("Still working on %s (started %s). Nothing else is sent to Tally until it ends; ask drafts again in a minute.", r, b.since.Format("15:04:05")), nil
	}
	b.running, b.since = what, time.Now()
	b.mu.Unlock()
	type res struct {
		s   string
		err error
	}
	ch := make(chan res, 1)
	go func() {
		s, err := f()
		if err != nil {
			s = "Error: " + err.Error()
		}
		ch <- res{s, err}
	}()
	select {
	case r := <-ch:
		b.mu.Lock()
		b.running = ""
		b.mu.Unlock()
		return r.s, r.err
	case <-time.After(postWait):
		go func() {
			r := <-ch
			b.mu.Lock()
			b.running, b.result = "", "Result of "+what+" (finished in the background):\n"+r.s
			b.mu.Unlock()
		}()
		return fmt.Sprintf("%s is taking longer than %d s (Tally busy or a large batch). It carries on in the background; ask drafts (list) in a minute for the result. Do not post the same drafts again meanwhile.", what, int(postWait.Seconds())), nil
	}
}

// take returns a finished background result once (empty when none), or a running note.
func (b *bgPost) take() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.running != "" {
		return fmt.Sprintf("Still working on %s (started %s).\n", b.running, b.since.Format("15:04:05"))
	}
	r := b.result
	b.result = ""
	if r != "" {
		r += "\n\n"
	}
	return r
}
