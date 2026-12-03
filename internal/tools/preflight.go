package tools

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/mayagurutech/tallyguru/internal/onboard"
)

// preflight checks, before any post or change, that TallyPrime answers on its port and has the
// target company loaded. It returns a plain-language refusal ("" when fine) and warnings.
// Nothing is changed when it refuses: drafts keep their status.
func (e *Env) preflight(company string) (refuse string, warns []string) {
	if n := tallyProcesses(); n > 1 {
		warns = append(warns, fmt.Sprintf("%d TallyPrime programs are running. Only one can serve the port; close the others so the right company gets the entries.", n))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	cs, err := onboard.OpenCompanies(ctx, e.Tally)
	if err != nil {
		port := e.Tally.URL[strings.LastIndex(e.Tally.URL, ":")+1:]
		if errors.Is(err, syscall.ECONNREFUSED) || strings.Contains(err.Error(), "refused") {
			return fmt.Sprintf("Nothing posted: TallyPrime isn't listening on port %s. Is it open, with the server enabled under F1 > Settings > Connectivity? "+
				"Drafts are kept as they are; post them again once Tally is open.", port), warns
		}
		return fmt.Sprintf("Nothing posted: TallyPrime did not answer on port %s (%v). It may be busy; try again in a minute. Drafts are kept as they are.", port, err), warns
	}
	var names []string
	for _, c := range cs {
		if strings.EqualFold(c.Name, company) {
			return "", warns
		}
		names = append(names, c.Name)
	}
	open := "no company"
	if len(names) > 0 {
		open = strings.Join(names, ", ")
	}
	return fmt.Sprintf("Nothing posted: TallyPrime on this port has %s open, not %s. Open %s in that Tally window (or close the other Tally) and post again. Drafts are kept as they are.",
		open, company, company), warns
}

// tallyProcesses counts running TallyPrime programs (Windows process list; 0 elsewhere or on error).
func tallyProcesses() int {
	if runtime.GOOS != "windows" {
		return 0
	}
	cmd := exec.Command("tasklist", "/FI", "IMAGENAME eq tally.exe", "/NH", "/FO", "CSV")
	hideWindow(cmd)
	out, err := cmd.Output()
	if err != nil {
		return 0
	}
	return strings.Count(strings.ToLower(string(out)), "\"tally.exe\"")
}
