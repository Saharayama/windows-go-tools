package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

const createNoWindow = 0x08000000 // CREATE_NO_WINDOW

func main() {
	localAppData := os.Getenv("LOCALAPPDATA")
	exePath := filepath.Join(localAppData, `Programs\Zed\bin\Zed.exe`)
	args := append([]string{"-n"}, os.Args[1:]...)
	cmd := exec.Command(exePath, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow}
	if err := cmd.Start(); err != nil {
		panic(err)
	}
}
