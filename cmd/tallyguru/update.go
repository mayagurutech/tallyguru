package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/mayagurutech/tallyguru/internal/statuspage"
)

// Exit codes for the background helper: the tool is in use (try again soon), and the same
// while a newer release is waiting (the helper tells the user after a day).
const (
	exitInUse   = 3
	exitWaiting = 4
)

// runUpdate installs the newest release quietly, but only while nothing else runs this program
// (Claude's server, the panel): the installer would close them and cut Claude off mid-chat.
func runUpdate() error {
	if strings.HasSuffix(version, "-dev") {
		fmt.Println("Development build: update it from the source code.")
		return nil
	}
	if othersRunning() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		tag, newer := statuspage.NewerRelease(ctx, version)
		cancel()
		if newer {
			fmt.Printf("%s is ready, but the tool is in use (an AI app or the control panel). Close them to install it.\n", tag)
			os.Exit(exitWaiting)
		}
		fmt.Println("The tool is in use (Claude or the control panel); trying again later.")
		os.Exit(exitInUse)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	tag, path, err := statuspage.FetchUpdate(ctx, version)
	if err != nil {
		return err
	}
	if path == "" {
		fmt.Printf("Up to date (%s).\n", version)
		return nil
	}
	if othersRunning() { // Claude may have started during the download
		fmt.Printf("%s is ready, but the tool is in use; trying again later.\n", tag)
		os.Exit(exitWaiting)
	}
	// /auto=1: the installer does not open the control panel afterwards.
	cmd := exec.Command(path, "/VERYSILENT", "/SUPPRESSMSGBOXES", "/NORESTART", "/CLOSEAPPLICATIONS", "/FORCECLOSEAPPLICATIONS", "/auto=1")
	if err := cmd.Start(); err != nil {
		return err
	}
	fmt.Printf("Installing %s quietly (you have %s).\n", tag, version)
	return nil
}
