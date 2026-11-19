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
	t.Setenv("ALLOW_LIVE", "")
	DevBuild = "0"
	defer func() { DevBuild = "1" }()
	if CheckCompany("Real Client Pvt Ltd") != nil {
		t.Error("release build must allow reading any company")
	}
	if CheckWrite("Real Client Pvt Ltd") == nil {
		t.Error("release build must still refuse writes until switched on")
	}
}

func TestLiveWritesPerCompany(t *testing.T) {
	t.Setenv("ALLOW_LIVE_WRITES", "")
	defer SetLiveWrites(nil)
	if CheckWrite("Advancetech Solution") == nil {
		t.Fatal("live company writable by default")
	}
	SetLiveWrites([]string{"advancetech solution"})
	if err := CheckWrite("Advancetech Solution"); err != nil {
		t.Error(err)
	}
	if CheckWrite("Other Co") == nil {
		t.Error("switch for one company opened another")
	}
}
