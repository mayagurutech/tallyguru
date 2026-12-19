package main

import (
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// othersRunning reports whether another tallyguru.exe runs FROM THIS PROGRAM'S FOLDER
// (Claude's server, the panel): those are what the installer would close. Copies elsewhere
// (a development build, a copy an AI app keeps in its own folder) are not touched by the
// installer, so they must not hold back the update.
func othersRunning() bool {
	self, err := os.Executable()
	if err != nil {
		return true
	}
	dir := strings.ToLower(filepath.Dir(self))
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return true // cannot tell: do not risk closing Claude's server
	}
	defer windows.CloseHandle(snap)
	var pe windows.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	me := uint32(os.Getpid())
	for err = windows.Process32First(snap, &pe); err == nil; err = windows.Process32Next(snap, &pe) {
		if pe.ProcessID == me || !strings.EqualFold(windows.UTF16ToString(pe.ExeFile[:]), "tallyguru.exe") {
			continue
		}
		p, ok := procPath(pe.ProcessID)
		if !ok || strings.EqualFold(filepath.Dir(p), dir) {
			return true // unknown path counts as ours, to be safe
		}
	}
	return false
}

func procPath(pid uint32) (string, bool) {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return "", false
	}
	defer windows.CloseHandle(h)
	buf := make([]uint16, windows.MAX_LONG_PATH)
	n := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &n); err != nil {
		return "", false
	}
	return windows.UTF16ToString(buf[:n]), true
}
