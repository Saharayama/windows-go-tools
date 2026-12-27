package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func TestDirectoryPath(t *testing.T) {
	tail := strings.Repeat(`dir\`, 70) + "output"
	for _, tc := range []struct{ path, want string }{
		{`C:\short`, `C:\short`},
		{`C:\` + tail, `\\?\C:\` + tail},
		{`\\host\share\` + tail, `\\?\UNC\host\share\` + tail},
		{`\\?\C:\` + tail, `\\?\C:\` + tail},
		{`\\?\UNC\host\share\` + tail, `\\?\UNC\host\share\` + tail},
		{`\\.\C:\` + tail, `\\.\C:\` + tail},
	} {
		got, err := directoryPath(tc.path)
		if err != nil || got != tc.want {
			t.Errorf("directoryPath(%q) = %q, %v, want %q", tc.path, got, err, tc.want)
		}
	}
}

func TestLongOutputPath(t *testing.T) {
	dir := filepath.Join(t.TempDir(), strings.Repeat("a", 140), strings.Repeat("b", 140))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	failure := errors.New("extraction failed")
	e := extractor{
		run: func(_, output string) error {
			requireExists(t, output)
			return failure
		},
		remove: os.Remove,
	}
	for _, root := range []string{dir, `\\?\` + dir} {
		archive := filepath.Join(root, "archive.zip")
		writeFile(t, archive, "original")
		if err := e.extractAll(t.Context(), []string{archive}); !errors.Is(err, failure) {
			t.Fatal(err)
		}
		requireExists(t, archive)
		requireMissing(t, filepath.Join(root, "archive"))
	}
}

func TestCleanupSharingViolation(t *testing.T) {
	dir := t.TempDir()
	archive := filepath.Join(dir, "archive.zip")
	writeFile(t, archive, "original")
	failure := errors.New("extraction failed")
	e := extractor{
		run: func(_, output string) error {
			// Deny delete sharing until cleanup has been attempted.
			lock, err := os.Open(output)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { lock.Close() })
			return failure
		},
		remove: os.Remove,
	}
	err := e.extractAll(t.Context(), []string{archive})
	const sharingViolation = syscall.Errno(32) // ERROR_SHARING_VIOLATION
	if !errors.Is(err, failure) || !errors.Is(err, sharingViolation) {
		t.Fatalf("expected both extraction and cleanup errors, got %v", err)
	}
	requireExists(t, archive)
	requireExists(t, filepath.Join(dir, "archive"))
}
