package main

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

func setDeveloperMode(enabled bool) error {
	elevated, err := isElevated()
	if err != nil {
		return fmt.Errorf("check elevation: %w", err)
	}
	dir, err := systemDirectory()
	if err != nil {
		return fmt.Errorf("get system directory: %w", err)
	}
	path, args := changeCommand(dir, runtime.GOARCH, elevated, enabled)
	return runChangeCommand(exec.Command(path, args...))
}

func runChangeCommand(cmd *exec.Cmd) error {
	output, err := cmd.CombinedOutput()
	if err == nil {
		return nil
	}
	name := filepath.Base(cmd.Path)
	if message := strings.TrimSpace(string(output)); message != "" {
		return fmt.Errorf("%s failed: %w: %s", name, err, message)
	}
	return fmt.Errorf("%s failed: %w", name, err)
}

func changeCommand(dir, arch string, elevated, enabled bool) (string, []string) {
	data := "0"
	if enabled {
		data = "1"
	}
	// Only the 32-bit caller can use Sysnative. The native sudo resolves System32 itself.
	launchDir := dir
	if arch == "386" {
		launchDir = filepath.Join(filepath.Dir(dir), "Sysnative")
	}
	args := []string{"add", "HKLM\\" + localKey, "/v", valueName, "/t", "REG_DWORD", "/d", data, "/f", "/reg:64"}
	if elevated {
		return filepath.Join(launchDir, "reg.exe"), args
	}
	reg := filepath.Join(dir, "reg.exe")
	return filepath.Join(launchDir, "sudo.exe"), append([]string{"run", "--disable-input", "--", reg}, args...)
}

func isElevated() (bool, error) {
	token, err := syscall.OpenCurrentProcessToken()
	if err != nil {
		return false, err
	}
	defer token.Close()
	var elevated, size uint32
	err = syscall.GetTokenInformation(token, syscall.TokenElevation, (*byte)(unsafe.Pointer(&elevated)), 4, &size)
	return elevated != 0, err
}

func systemDirectory() (string, error) {
	getDirectory := syscall.NewLazyDLL("kernel32.dll").NewProc("GetSystemDirectoryW")
	var buf [syscall.MAX_PATH]uint16
	n, _, err := getDirectory.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 {
		return "", err
	}
	if n >= uintptr(len(buf)) {
		return "", syscall.ERROR_INSUFFICIENT_BUFFER
	}
	return syscall.UTF16ToString(buf[:n]), nil
}
