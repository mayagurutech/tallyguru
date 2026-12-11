package tools

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/mayagurutech/tallyguru/internal/auth"
	"github.com/mayagurutech/tallyguru/internal/config"
	"github.com/mayagurutech/tallyguru/internal/crypt"
	"github.com/mayagurutech/tallyguru/internal/onboard"
	"github.com/mayagurutech/tallyguru/internal/store"
	"github.com/mayagurutech/tallyguru/internal/syncjob"
	"github.com/mayagurutech/tallyguru/internal/tally"
)

const fakeCompanies = `<ENVELOPE><BODY><DATA><COLLECTION><COMPANY NAME="TEST MCP"><GUID>c1</GUID><BOOKSFROM>20250401</BOOKSFROM></COMPANY>` +
	`<COMPANY NAME="Other Co"><GUID>c2</GUID><BOOKSFROM>20250401</BOOKSFROM></COMPANY></COLLECTION></DATA></BODY></ENVELOPE>`

// fakeTally answers the company list; anything else gets an empty collection.
func fakeTally(t *testing.T) *tally.Client {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if strings.Contains(string(b), "Company") && !strings.Contains(string(b), "Ledger") {
			io.WriteString(w, fakeCompanies)
			return
		}
		io.WriteString(w, `<ENVELOPE><BODY><DATA><COLLECTION> </COLLECTION></DATA></BODY></ENVELOPE>`)
	}))
	t.Cleanup(srv.Close)
	host, port, _ := net.SplitHostPort(strings.TrimPrefix(srv.URL, "http://"))
	p, _ := strconv.Atoi(port)
	return tally.NewClient(host, p)
}

func connectEnv(t *testing.T, c *tally.Client) *Env {
	root := t.TempDir()
	box, err := crypt.LoadOrCreate(root)
	if err != nil {
		t.Fatal(err)
	}
	runSync = func(context.Context, *tally.Client, syncjob.Job) (syncjob.Result, error) {
		return syncjob.Result{Mode: "full"}, nil
	}
	t.Cleanup(func() { // let a background sync finish before the folder is removed
		for i := 0; i < 200 && bg.busy(); i++ {
			time.Sleep(50 * time.Millisecond)
		}
		runSync = syncjob.Run
		bg = bgSync{}
	})
	return &Env{Root: root, Cfg: config.Default(), Box: box, Now: time.Now, Tally: c}
}

func authorised(e *Env, company string) bool {
	_, err := (auth.Store{Dir: store.Label{Company: company, Source: store.Live}.Dir(e.Root), Box: e.Box}).Valid(company, e.Now())
	return err == nil
}

func TestConnectTallyDown(t *testing.T) {
	e := connectEnv(t, tally.NewClient("127.0.0.1", 1))
	s, err := e.companyConnect(map[string]any{})
	if err != nil || !strings.Contains(s, "Connectivity") {
		t.Fatalf("want the Tally setting steps, got %q %v", s, err)
	}
}

func TestConnectListsThenAsksUser(t *testing.T) {
	e := connectEnv(t, fakeTally(t))
	s, _ := e.companyConnect(map[string]any{})
	if !strings.Contains(s, "TEST MCP") || !strings.Contains(s, "Other Co") || !strings.Contains(s, "Say which") {
		t.Fatalf("list: %q", s)
	}
	// First call: the notice comes back for the user; nothing is recorded or read.
	asked, err := e.syncNow(map[string]any{"company": "test"})
	if err != nil || !strings.Contains(asked, "Digital Personal Data Protection Act") || !strings.Contains(asked, "TEST MCP") ||
		!strings.Contains(asked, "every company") || onboard.HasAnnual(e.Root, e.Box, e.Now()) {
		t.Fatalf("the user must see the notice first: %q %v", asked, err)
	}
	s, err = e.syncNow(map[string]any{"company": "test", "agree": "I AGREE"})
	if err != nil || !strings.Contains(s, "Sync started") || !onboard.HasAnnual(e.Root, e.Box, e.Now()) {
		t.Fatalf("connect: %q %v", s, err)
	}
	if c, _ := config.Load(e.Root); c.Agreed == "" {
		t.Error("disclaimer acceptance not recorded")
	}
	// A second company this year: no second question.
	for bg.busy() {
		time.Sleep(10 * time.Millisecond)
	}
	if s, err := e.syncNow(map[string]any{"company": "Other Co"}); err != nil || !strings.Contains(s, "Sync started") {
		t.Fatalf("second company: %q %v", s, err)
	}
}

func TestConnectWrongWords(t *testing.T) {
	e := connectEnv(t, fakeTally(t))
	if _, err := e.companyConnect(map[string]any{"company": "TEST MCP", "agree": "ok"}); err == nil || authorised(e, "TEST MCP") {
		t.Fatal("anything but the typed words must be refused")
	}
}

func TestStartupNote(t *testing.T) {
	e := connectEnv(t, fakeTally(t))
	st, _ := store.Open(e.Root, store.Label{Company: "TEST MCP", Source: store.Live})
	st.Close()
	n := e.StartupNote()
	if !strings.Contains(n, "TEST MCP (connected)") || !strings.Contains(n, "Other Co (not connected: sync_now connects it)") {
		t.Fatalf("note: %q", n)
	}
	if (&Env{Root: e.Root, Tally: tally.NewClient("127.0.0.1", 1)}).StartupNote() != "" {
		t.Error("Tally closed: no note")
	}
}

// A long sync (first sync of many years) must not hold up sync_now: the server answers one
// call at a time, so a foreground sync made that call and every later one time out.
func TestSyncNowLongSyncRunsInBackground(t *testing.T) {
	e := connectEnv(t, fakeTally(t))
	if s, err := e.syncNow(map[string]any{"company": "TEST MCP", "agree": "I AGREE"}); err != nil || !strings.Contains(s, "Sync started") {
		t.Fatalf("connect: %q %v", s, err)
	}
	bg.wait(5 * time.Second)
	l := store.Label{Company: "TEST MCP", Source: store.Live}
	st, _ := store.Open(e.Root, l)
	st.Close()
	if _, err := auth.CoverFromAnnual(auth.Store{Dir: e.Root, Box: e.Box}, auth.Store{Dir: l.Dir(e.Root), Box: e.Box},
		l.Company, "", string(l.Source), e.Now()); err != nil {
		t.Fatal(err)
	}

	release := make(chan struct{})
	runSync = func(context.Context, *tally.Client, syncjob.Job) (syncjob.Result, error) {
		<-release
		return syncjob.Result{Mode: "full"}, nil
	}
	old := syncWait
	syncWait = 100 * time.Millisecond
	defer func() { syncWait = old }()
	t0 := time.Now()
	s, err := e.syncNow(map[string]any{"company": "TEST MCP"})
	if err != nil || !strings.Contains(s, "running in the background") || time.Since(t0) > 2*time.Second {
		t.Fatalf("sync_now must answer quickly: %q %v after %s", s, err, time.Since(t0))
	}
	if s, _ := e.syncStatus(map[string]any{"company": "TEST MCP"}); !strings.Contains(s, "running for") {
		t.Fatalf("status while running: %q", s)
	}
	close(release)
	bg.wait(5 * time.Second)
	if _, s := bg.view("TEST MCP"); !strings.Contains(s, "finished") {
		t.Fatalf("result: %q", s)
	}
}
