package config

import "testing"

func TestCheckCompany(t *testing.T) {
	t.Setenv("ALLOW_LIVE", "")
	if CheckCompany("TEST MCP") != nil || CheckCompany(" test mcp ") != nil {
		t.Error("TEST MCP must be allowed")
	}
	if CheckCompany("Real Client Pvt Ltd") == nil {
		t.Error("other company must be refused")
	}
	t.Setenv("ALLOW_LIVE", "1")
	if CheckCompany("Real Client Pvt Ltd") != nil {
		t.Error("ALLOW_LIVE=1 must allow")
	}
}
