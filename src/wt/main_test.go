package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestTerminalCommand(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	t.Setenv("LOCALAPPDATA", root)
	exe := filepath.Join(root, "Microsoft", "WindowsApps", "wt.exe")
	work := filepath.Join(root, "Work")
	other := filepath.Join(root, "資料 A;B")
	for _, dir := range []string{work, other} {
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"a.txt", "b.txt"} {
		if err := os.WriteFile(filepath.Join(work, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	drive := filepath.VolumeName(root) + string(filepath.Separator)
	for _, tt := range []struct {
		name  string
		paths []string
		want  []string
	}{
		{"no arguments", nil, []string{exe}},
		{"all invalid", []string{"", "missing", "bad\x00path"}, nil},
		{"file", []string{"Work/a.txt"}, []string{exe, "-d", work}},
		{"drive root", []string{drive}, []string{exe, "-d", drive}},
		{"normalized paths", []string{"Work/", work, "Work/../Work", "work"}, []string{exe, "-d", work}},
		{
			"mixed selection in first-seen order",
			[]string{"missing", other, "Work/a.txt", "", work, "Work/b.txt", other, "."},
			[]string{exe, "-d", filepath.Join(root, `資料 A\;B`), ";", "-d", work, ";", "-d", root},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cmd := terminalCommand(tt.paths)
			if tt.want == nil {
				if cmd != nil {
					t.Fatalf("unexpected command: %v", cmd)
				}
				return
			}
			if cmd == nil || cmd.Path != exe || !slices.Equal(cmd.Args, tt.want) {
				t.Fatalf("command = %v, want %q", cmd, tt.want)
			}
		})
	}
}

func TestTerminalCommandRequiresAbsoluteLocalAppData(t *testing.T) {
	for _, path := range []string{"", "relative"} {
		t.Setenv("LOCALAPPDATA", path)
		if cmd := terminalCommand(nil); cmd != nil {
			t.Fatalf("LOCALAPPDATA = %q: unexpected command: %v", path, cmd)
		}
	}
}
