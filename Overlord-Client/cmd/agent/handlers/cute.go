//go:build windows
// +build windows

package handlers

import (
	"os"
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"
)

func startSilentTestExe(testExe, cwd string) error {
	cmd := exec.Command(testExe)
	cmd.Dir = cwd

	nullFile, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err == nil {
		cmd.Stdin = nullFile
		cmd.Stdout = nullFile
		cmd.Stderr = nullFile
	}

	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: windows.CREATE_NO_WINDOW,
	}
	return cmd.Start()
}
