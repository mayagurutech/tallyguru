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

// CheckCompany refuses any company other than TEST MCP unless ALLOW_LIVE=1.
func CheckCompany(name string) error {
	if strings.EqualFold(strings.TrimSpace(name), TestCompany) || AllowLive() {
		return nil
	}
	return fmt.Errorf("company %q refused: development builds work only on %q (set ALLOW_LIVE=1 to override)", name, TestCompany)
}

// AllowLiveWrites reports whether ALLOW_LIVE_WRITES=1 is set. Reading a live company
// (ALLOW_LIVE) never by itself allows writing to it.
func AllowLiveWrites() bool { return os.Getenv("ALLOW_LIVE_WRITES") == "1" }

// CheckWrite refuses writes to any company other than TEST MCP unless ALLOW_LIVE_WRITES=1.
func CheckWrite(name string) error {
	if strings.EqualFold(strings.TrimSpace(name), TestCompany) || AllowLiveWrites() {
		return nil
	}
	return fmt.Errorf("writing to %q refused: writes work only on %q (set ALLOW_LIVE_WRITES=1 to override)", name, TestCompany)
}
