package config

import "testing"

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
