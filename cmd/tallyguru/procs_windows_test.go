package main

import "testing"

// The test binary is not tallyguru.exe, and no copy runs from its temp folder.
func TestOthersRunningOutsideInstallFolder(t *testing.T) {
	if othersRunning() {
		t.Error("copies outside this program's folder must not count as in use")
	}
}
