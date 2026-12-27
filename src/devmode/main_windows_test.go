package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	off := state{configured: true}
	on := state{configured: true, enabled: true}
	managed := state{configured: true, managed: true}
	failure := errors.New("failed")
	for _, tt := range []struct {
		name        string
		args        []string
		states      []state
		readErrorAt int
		writeError  error
		writes      []bool
		code        int
		output      string
	}{
		{name: "default", states: []state{on}, output: "Developer Mode is ON."},
		{name: "status", args: []string{"status"}, states: []state{{}}, output: "Developer Mode is OFF (local setting not configured)."},
		{name: "managed status", args: []string{"status"}, states: []state{managed}, output: "managed by Group Policy"},
		{name: "help", args: []string{"--help"}, output: usage},
		{name: "unknown", args: []string{"enable"}, code: 1, output: usage},
		{name: "extra", args: []string{"on", "off"}, code: 1, output: usage},
		{name: "empty", args: []string{""}, code: 1, output: usage},
		{name: "already on", args: []string{"on"}, states: []state{on}, output: "Developer Mode is already ON."},
		{name: "already off", args: []string{"off"}, states: []state{off}, output: "Developer Mode is already OFF."},
		{name: "unconfigured off", args: []string{"off"}, states: []state{{}}, output: "Developer Mode is already OFF."},
		{name: "enable", args: []string{"on"}, states: []state{{}, on}, writes: []bool{true}, output: "Developer Mode is now ON."},
		{name: "disable", args: []string{"off"}, states: []state{on, off}, writes: []bool{false}, output: "Developer Mode is now OFF."},
		{name: "blocked", args: []string{"on"}, states: []state{managed}, code: 1, output: "managed by Group Policy"},
		{name: "blocked same state", args: []string{"off"}, states: []state{managed}, code: 1, output: "managed by Group Policy"},
		{name: "read failure", args: []string{"on"}, states: []state{{}}, readErrorAt: 1, code: 1, output: "failed"},
		{name: "write failure", args: []string{"on"}, states: []state{off}, writes: []bool{true}, writeError: failure, code: 1, output: "failed"},
		{name: "verify failure", args: []string{"off"}, states: []state{on, off}, readErrorAt: 2, writes: []bool{false}, code: 1, output: "verification failed"},
		{name: "unchanged", args: []string{"on"}, states: []state{off, off}, writes: []bool{true}, code: 1, output: "verification failed"},
		{name: "missing after write", args: []string{"off"}, states: []state{on, {}}, writes: []bool{false}, code: 1, output: "verification failed"},
		{name: "policy applied", args: []string{"off"}, states: []state{on, managed}, writes: []bool{false}, code: 1, output: "managed by Group Policy"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			var reads int
			var writes []bool
			read := func() (state, error) {
				reads++
				if reads > len(tt.states) {
					t.Fatal("unexpected read")
				}
				if reads == tt.readErrorAt {
					return state{}, failure
				}
				return tt.states[reads-1], nil
			}
			write := func(enabled bool) error {
				writes = append(writes, enabled)
				return tt.writeError
			}
			code := run(tt.args, &stdout, &stderr, read, write)
			if code != tt.code || reads != len(tt.states) || !reflect.DeepEqual(writes, tt.writes) {
				t.Fatalf("code=%d reads=%d writes=%v", code, reads, writes)
			}
			output, other := stdout.String(), stderr.String()
			if tt.code != 0 {
				output, other = other, output
			}
			if !strings.Contains(output, tt.output) || other != "" {
				t.Fatalf("stdout=%q stderr=%q", stdout.String(), stderr.String())
			}
		})
	}
}

func TestChangeCommand(t *testing.T) {
	const dir = "C:\\Windows\\System32"
	const reg = dir + "\\reg.exe"
	for _, tt := range []struct {
		arch      string
		launchDir string
	}{
		{"amd64", dir},
		{"386", "C:\\Windows\\Sysnative"},
	} {
		t.Run(tt.arch, func(t *testing.T) {
			args := []string{"add", "HKLM\\SOFTWARE\\Microsoft\\Windows\\CurrentVersion\\AppModelUnlock",
				"/v", "AllowDevelopmentWithoutDevLicense", "/t", "REG_DWORD", "/d", "1", "/f", "/reg:64"}
			path, got := changeCommand(dir, tt.arch, true, true)
			if path != tt.launchDir+"\\reg.exe" || !reflect.DeepEqual(got, args) {
				t.Fatalf("elevated: %q %q", path, got)
			}
			args[7] = "0"
			path, got = changeCommand(dir, tt.arch, false, false)
			want := append([]string{"run", "--disable-input", "--", reg}, args...)
			if path != tt.launchDir+"\\sudo.exe" || !reflect.DeepEqual(got, want) {
				t.Fatalf("unelevated: %q %q", path, got)
			}
		})
	}
}

func TestChangeCommandDiagnostics(t *testing.T) {
	// Run the test binary as a failing command without invoking sudo or reg.
	if os.Getenv("DEVMODE_TEST_COMMAND") == "fail" {
		fmt.Fprintln(os.Stdout, "stdout diagnostic")
		fmt.Fprintln(os.Stderr, "stderr diagnostic")
		os.Exit(7)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestChangeCommandDiagnostics$")
	cmd.Env = append(os.Environ(), "DEVMODE_TEST_COMMAND=fail")
	err := runChangeCommand(cmd)
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 7 {
		t.Fatalf("expected wrapped exit code 7, got %v", err)
	}
	for _, want := range []string{filepath.Base(cmd.Path), exitErr.Error(), "stdout diagnostic", "stderr diagnostic"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("missing %q in %v", want, err)
		}
	}
}

func TestNoChangeSkipsElevationAndWrite(t *testing.T) {
	for _, command := range []string{"on", "off"} {
		read := func() (state, error) {
			return state{configured: true, enabled: command == "on"}, nil
		}
		write := func(bool) error {
			t.Fatalf("%s: unexpected call to the elevation and write path", command)
			return nil
		}
		var stdout, stderr bytes.Buffer
		if code := run([]string{command}, &stdout, &stderr, read, write); code != 0 {
			t.Fatalf("%s: %s", command, stderr.String())
		}
	}
}
