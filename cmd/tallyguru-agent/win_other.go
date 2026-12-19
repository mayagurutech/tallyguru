//go:build !windows

package main

import "os/exec"

func hide(*exec.Cmd) {}

func firstInstance() bool { return true }

func notify(title, text string) {}
