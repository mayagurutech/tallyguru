// Package config holds settings and safety switches.
package config

import (
	"fmt"
	"os"
	"strings"
)

// TestCompany is the only company allowed during development.
const TestCompany = "TEST MCP"

// AllowLive reports whether ALLOW_LIVE=1 is set.
func AllowLive() bool { return os.Getenv("ALLOW_LIVE") == "1" }

// DevBuild is "1" for local development builds. Release builds set it to "0" with
// -ldflags "-X github.com/mayagurutech/tallyguru/internal/config.DevBuild=0", so users can read
// their own companies. Writes stay guarded by CheckWrite in every build.
var DevBuild = "1"

// CheckCompany refuses, in development builds, any company other than TEST MCP unless ALLOW_LIVE=1.
func CheckCompany(name string) error {
	if DevBuild != "1" || strings.EqualFold(strings.TrimSpace(name), TestCompany) || AllowLive() {
		return nil
	}
	return fmt.Errorf("company %q refused: development builds work only on %q (set ALLOW_LIVE=1 to override)", name, TestCompany)
}

// AllowLiveWrites reports whether ALLOW_LIVE_WRITES=1 is set. Reading a live company
// (ALLOW_LIVE) never by itself allows writing to it.
func AllowLiveWrites() bool { return os.Getenv("ALLOW_LIVE_WRITES") == "1" }

// liveWrites are companies the user switched live writes on for in the control panel.
var liveWrites = map[string]bool{}

// SetLiveWrites loads the per-company switches from the config.
func SetLiveWrites(names []string) {
	liveWrites = map[string]bool{}
	for _, n := range names {
		liveWrites[strings.ToLower(strings.TrimSpace(n))] = true
	}
}

// CheckWrite refuses writes to any company other than TEST MCP unless the user switched live
// writes on for it (control panel) or ALLOW_LIVE_WRITES=1.
func CheckWrite(name string) error {
	if strings.EqualFold(strings.TrimSpace(name), TestCompany) || AllowLiveWrites() || liveWrites[strings.ToLower(strings.TrimSpace(name))] {
		return nil
	}
	return fmt.Errorf("writing to %q refused: writes work only on %q (switch on live writes for it in the control panel)", name, TestCompany)
}
