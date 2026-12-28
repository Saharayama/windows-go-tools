package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	cmd := terminalCommand(os.Args[1:])
	if cmd == nil || cmd.Start() != nil {
		os.Exit(1)
	}
}

func terminalCommand(paths []string) *exec.Cmd {
	// Use the app execution alias directly so we never find our own wt.exe on PATH.
	localAppData := os.Getenv("LOCALAPPDATA")
	if !filepath.IsAbs(localAppData) {
		return nil
	}
	exePath := filepath.Join(localAppData, "Microsoft", "WindowsApps", "wt.exe")

	dirs := directories(paths)
	if len(paths) > 0 && len(dirs) == 0 {
		return nil
	}

	var args []string
	for i, dir := range dirs {
		if i > 0 {
			args = append(args, ";")
		}
		// Windows Terminal also parses semicolons inside individual arguments.
		args = append(args, "-d", strings.ReplaceAll(dir, ";", `\;`))
	}
	return exec.Command(exePath, args...)
}

func directories(paths []string) []string {
	var dirs []string
	seen := make(map[string]bool)
	for _, path := range paths {
		if path == "" {
			continue
		}
		dir, err := filepath.Abs(path)
		if err != nil {
			continue
		}
		info, err := os.Stat(dir)
		if err != nil {
			continue
		}
		if info.Mode().IsRegular() {
			dir = filepath.Dir(dir)
		} else if !info.IsDir() {
			continue
		}

		key := strings.ToLower(dir)
		if !seen[key] {
			seen[key] = true
			dirs = append(dirs, dir)
		}
	}
	return dirs
}
