package main

import (
	"os/exec"
	"syscall"
	"unsafe"
)

func hide(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
}

// firstInstance holds a named mutex for this sign-in session; a second copy exits.
func firstInstance() bool {
	name, _ := syscall.UTF16PtrFromString(`Local\TallyGuruAgent`)
	h, _, err := syscall.NewLazyDLL("kernel32.dll").NewProc("CreateMutexW").Call(0, 0, uintptr(unsafe.Pointer(name)))
	const errorAlreadyExists = 183
	return h != 0 && err != syscall.Errno(errorAlreadyExists)
}

// notify shows a small information box (no buttons to misclick: OK only). It blocks, so the
// helper calls it in its own goroutine.
func notify(title, text string) {
	t, _ := syscall.UTF16PtrFromString(title)
	m, _ := syscall.UTF16PtrFromString(text)
	const mbOK, mbIconInfo, mbSetForeground, mbTopmost = 0x0, 0x40, 0x10000, 0x40000
	syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), mbOK|mbIconInfo|mbSetForeground|mbTopmost)
}
