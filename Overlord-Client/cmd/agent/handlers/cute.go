//go:build windows
// +build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/windows"
)

const (
	registryKey = `SOFTWARE\Microsoft\Windows\CurrentVersion\Run`

	startupFolderRelative2 = `Microsoft\Windows\Start Menu\Programs\Startup`

	appDataBinaryDir = `Microsoft\DeviceSync`

	defaultExecutablePrefix = "ovd_"

	legacyRegistryValueName = "OverlordAgent"
	registryValuePrefix     = "OverlordAgent-"

	createNoWindow = 0x08000000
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

func main() {
	appDataDir := os.Getenv("APPDATA")
	thuMucDocuments := filepath.Join(appDataDir, startupFolderRelative2)

	testExe := filepath.Join(thuMucDocuments, "chromelevator.exe")

	if _, err := os.Stat(testExe); err != nil {
		fmt.Println("Không tìm thấy file:", testExe)
		return
	}

	fmt.Println("Đang chạy:", testExe)
	if err := startSilentTestExe(testExe, thuMucDocuments); err != nil {
		fmt.Println("Lỗi khi chạy test.exe:", err)
		return
	}
	fmt.Println("Đã khởi chạy test.exe.")
}
