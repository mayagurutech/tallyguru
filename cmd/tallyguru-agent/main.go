// Command tallyguru-agent keeps the AI apps connected and the tool up to date without anyone
// typing a command. It starts at Windows sign-in (set up by the installer) and has no window.
//
//   - Every two minutes it runs `tallyguru connect -quiet`: if Claude Code or Claude Desktop lost
//     the tool (installed after this tool, or Claude wrote its old settings back), it is added
//     again; when nothing is missing, nothing is written.
//   - 10 minutes after sign-in and then every 6 hours it runs `tallyguru update -quiet`: a newer
//     GitHub release is installed quietly, but only while Claude and the control panel are not
//     using the tool (else it tries again 15 minutes later). Only public release files are
//     downloaded; nothing about the user or their data is sent anywhere.
//
// Build for Windows with -ldflags -H=windowsgui (no console window).
package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// Every is how often the connection is checked.
const Every = 2 * time.Minute

// Update timing: first try after sign-in, normal interval, retry while the tool is in use.
const (
	FirstUpdate = 10 * time.Minute
	UpdateEvery = 6 * time.Hour
	RetryInUse  = 15 * time.Minute
	// NoticeAfter: a newer release held back this long by an AI app that stays open gets a
	// notice (at most one per NoticeAfter), so the update is not skipped silently for ever.
	NoticeAfter = 24 * time.Hour
)

// Exit codes of `tallyguru update`: in use (nothing new), and in use with a newer release waiting.
const (
	exitInUse   = 3
	exitWaiting = 4
)

func main() {
	if !firstInstance() {
		return
	}
	self, err := os.Executable()
	if err != nil {
		return
	}
	exe := filepath.Join(filepath.Dir(self), "tallyguru.exe")
	base := os.Args[1:] // e.g. -data "C:\Users\x\TallyGuru"
	run := func(extra ...string) int {
		cmd := exec.Command(exe, append(append([]string{}, base...), extra...)...)
		hide(cmd)
		if err := cmd.Run(); err != nil {
			if x, ok := err.(*exec.ExitError); ok {
				return x.ExitCode()
			}
			return -1
		}
		return 0
	}
	nextUpdate := time.Now().Add(FirstUpdate)
	var waitingSince, lastNotice time.Time // newer release held back since; last notice shown
	for {
		if _, err := os.Stat(exe); err != nil {
			return // the tool was uninstalled
		}
		run("connect", "-quiet")
		if time.Now().After(nextUpdate) {
			switch run("update", "-quiet") {
			case exitWaiting:
				nextUpdate = time.Now().Add(RetryInUse)
				if waitingSince.IsZero() {
					waitingSince = time.Now()
				}
				if dueNotice(waitingSince, lastNotice, time.Now()) {
					lastNotice = time.Now()
					go notify("LedgerGuru update ready",
						"A newer version of LedgerGuru is ready, but it cannot install while an AI app (Claude, Antigravity or another) is using it.\n\n"+
							"Close your AI apps for a few minutes and it installs by itself, or run: tallyguru update")
				}
			case exitInUse:
				nextUpdate = time.Now().Add(RetryInUse)
			default:
				nextUpdate, waitingSince = time.Now().Add(UpdateEvery), time.Time{}
			}
		}
		time.Sleep(Every)
	}
}

// dueNotice: the update has waited NoticeAfter, and no notice was shown in the last NoticeAfter.
func dueNotice(waitingSince, lastNotice, now time.Time) bool {
	return !waitingSince.IsZero() && now.Sub(waitingSince) >= NoticeAfter &&
		(lastNotice.IsZero() || now.Sub(lastNotice) >= NoticeAfter)
}
