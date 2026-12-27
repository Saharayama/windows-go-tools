package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func requireExists(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); err != nil {
		t.Fatalf("expected %q to exist: %v", path, err)
	}
}

func requireMissing(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected %q to be missing, stat error = %v", path, err)
	}
}

func TestOutputPath(t *testing.T) {
	cases := []struct {
		name string
		stem string
	}{
		{"example.zip", "example"},
		{"example.7Z", "example"},
		{"example.gz", "example"},
		{"example.TAR", "example"},
		{"example.zst", "example"},
		{"example.tar.gz", "example.tar"},
		{"日本語 space.ZIP", "日本語 space"},
		{"-example.zip", "-example"},
		{"@example.zip", "@example"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			got, err := outputPath(filepath.Join(dir, tc.name))
			if err != nil {
				t.Fatal(err)
			}
			want := filepath.Join(dir, tc.stem)
			if got != want {
				t.Errorf("outputPath = %q, want %q", got, want)
			}
		})
	}
}

func TestInvalidOutputPath(t *testing.T) {
	for _, name := range []string{"file", "file.txt", ".zip", "file..zip", "file .zip"} {
		t.Run(name, func(t *testing.T) {
			if _, err := outputPath(filepath.Join(t.TempDir(), name)); err == nil {
				t.Fatal("expected an invalid archive name error")
			}
		})
	}
}

func TestSevenZipArgs(t *testing.T) {
	dir := t.TempDir()
	archive := filepath.Join(dir, "@日本語 archive.zip")
	output := filepath.Join(dir, "@日本語 archive")
	want := []string{"x", "-spd", "-o" + output, "--", archive}

	if got := sevenZipArgs(archive, output); !reflect.DeepEqual(got, want) {
		t.Errorf("sevenZipArgs = %q, want %q", got, want)
	}
}

func TestExtractSuccess(t *testing.T) {
	for _, ext := range []string{".zip", ".7z", ".gz", ".tar", ".zst", ".ZIP"} {
		t.Run(ext, func(t *testing.T) {
			dir := t.TempDir()
			archive := filepath.Join(dir, "日本語 file"+ext)
			output := filepath.Join(dir, "日本語 file")
			extracted := filepath.Join(output, "result.txt")
			writeFile(t, archive, "archive")

			e := extractor{
				run: func(gotArchive, gotOutput string) error {
					if gotArchive != archive || gotOutput != output {
						t.Fatalf("run called for %q, %q", gotArchive, gotOutput)
					}
					requireExists(t, archive)
					requireExists(t, output)
					return os.WriteFile(extracted, []byte("extracted"), 0o600)
				},
				remove: os.Remove,
			}

			if err := e.extractAll(t.Context(), []string{archive}); err != nil {
				t.Fatal(err)
			}

			requireMissing(t, archive)
			got, err := os.ReadFile(extracted)
			if err != nil || string(got) != "extracted" {
				t.Fatalf("extracted content = %q, error = %v", got, err)
			}
		})
	}
}

func TestExtractFailureRemovesEmptyOutput(t *testing.T) {
	for _, code := range []int{1, 2, 255} {
		t.Run(fmt.Sprint(code), func(t *testing.T) {
			dir := t.TempDir()
			archive := filepath.Join(dir, "archive.zip")
			writeFile(t, archive, "original")
			failure := fmt.Errorf("exit status %d", code)
			e := extractor{
				run:    func(_, _ string) error { return failure },
				remove: os.Remove,
			}
			if err := e.extractAll(t.Context(), []string{archive}); !errors.Is(err, failure) {
				t.Fatalf("expected %v, got %v", failure, err)
			}
			requireMissing(t, filepath.Join(dir, "archive"))
			requireExists(t, archive)
		})
	}
}

func TestReplacedDestinationIsPreserved(t *testing.T) {
	for _, tc := range []struct {
		name    string
		file    bool
		failure error
	}{
		{"file/failure", true, errors.New("extraction failed")},
		{"directory/failure", false, errors.New("extraction failed")},
		{"file/success", true, nil},
		{"directory/success", false, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			archive := filepath.Join(dir, "archive.zip")
			output := filepath.Join(dir, "archive")
			backup := filepath.Join(dir, "original-output")
			writeFile(t, archive, "original")
			e := extractor{
				run: func(_, out string) error {
					if err := os.Rename(out, backup); err != nil {
						t.Fatal(err)
					}
					if tc.file {
						writeFile(t, out, "replacement")
					} else if err := os.Mkdir(out, 0o755); err != nil {
						t.Fatal(err)
					}
					return tc.failure
				},
				remove: os.Remove,
			}
			err := e.extractAll(t.Context(), []string{archive})
			if err == nil || (tc.failure != nil && !errors.Is(err, tc.failure)) {
				t.Fatalf("expected replacement or extraction error, got %v", err)
			}
			requireExists(t, archive)
			requireExists(t, output)
			requireExists(t, backup)
		})
	}
}

func TestExtractFailurePreservesArchiveAndPartialOutput(t *testing.T) {
	for _, code := range []int{1, 2, 7, 8, 255} {
		t.Run(fmt.Sprint(code), func(t *testing.T) {
			dir := t.TempDir()
			archive := filepath.Join(dir, "archive.zip")
			output := filepath.Join(dir, "archive")
			writeFile(t, archive, "original")

			failure := fmt.Errorf("exit status %d", code)
			e := extractor{
				run: func(_, out string) error {
					writeFile(t, filepath.Join(out, "partial.txt"), "partial")
					return failure
				},
				remove: func(string) error {
					t.Fatal("archive removal must not be attempted")
					return nil
				},
			}

			if err := e.extractAll(t.Context(), []string{archive}); !errors.Is(err, failure) || strings.Contains(err.Error(), "cannot clean up") {
				t.Fatalf("expected only the original extraction error, got %v", err)
			}

			got, err := os.ReadFile(archive)
			if err != nil || string(got) != "original" {
				t.Fatalf("archive content = %q, error = %v", got, err)
			}
			requireExists(t, filepath.Join(output, "partial.txt"))
		})
	}
}

func TestExistingDestination(t *testing.T) {
	for _, directory := range []bool{false, true} {
		t.Run(fmt.Sprint(directory), func(t *testing.T) {
			dir := t.TempDir()
			archive := filepath.Join(dir, "archive.zip")
			output := filepath.Join(dir, "archive")
			writeFile(t, archive, "original")
			if directory {
				if err := os.Mkdir(output, 0o755); err != nil {
					t.Fatal(err)
				}
			} else {
				writeFile(t, output, "existing")
			}

			e := extractor{
				run: func(string, string) error {
					t.Fatal("must not extract into an existing destination")
					return nil
				},
				remove: func(string) error {
					t.Fatal("must not delete the archive")
					return nil
				},
			}

			if err := e.extractAll(t.Context(), []string{archive}); err == nil {
				t.Fatal("expected an existing destination error")
			}

			requireExists(t, archive)
			requireExists(t, output)
			if !directory {
				got, err := os.ReadFile(output)
				if err != nil || string(got) != "existing" {
					t.Fatalf("existing file content = %q, error = %v", got, err)
				}
			}
		})
	}
}

func TestInvalidInput(t *testing.T) {
	dir := t.TempDir()
	txt := filepath.Join(dir, "file.txt")
	archiveDir := filepath.Join(dir, "folder.zip")
	writeFile(t, txt, "not an archive")
	if err := os.Mkdir(archiveDir, 0o755); err != nil {
		t.Fatal(err)
	}

	e := extractor{
		run: func(string, string) error {
			t.Fatal("invalid input must not reach 7-Zip")
			return nil
		},
		remove: func(string) error {
			t.Fatal("invalid input must not be deleted")
			return nil
		},
	}

	for _, path := range []string{"", txt, archiveDir, filepath.Join(dir, "missing.zip")} {
		if err := e.extractAll(t.Context(), []string{path}); err == nil {
			t.Errorf("expected an error for %q", path)
		}
	}
	if err := e.extractAll(t.Context(), nil); err == nil {
		t.Error("expected an error for an empty argument list")
	}
	requireExists(t, txt)
	requireExists(t, archiveDir)
	requireMissing(t, filepath.Join(dir, "file"))
	requireMissing(t, filepath.Join(dir, "folder"))
	requireMissing(t, filepath.Join(dir, "missing"))
}

func TestSymlinkIsRejected(t *testing.T) {
	dir := t.TempDir()
	original := filepath.Join(dir, "original.zip")
	link := filepath.Join(dir, "link.zip")
	writeFile(t, original, "original")
	if err := os.Symlink(original, link); err != nil {
		t.Skipf("symbolic links unavailable: %v", err)
	}

	e := extractor{
		run: func(string, string) error {
			t.Fatal("must not follow an archive symlink")
			return nil
		},
		remove: func(string) error {
			t.Fatal("must not delete a symlink")
			return nil
		},
	}

	if err := e.extractAll(t.Context(), []string{link}); err == nil {
		t.Fatal("expected a symlink error")
	}

	requireExists(t, original)
	requireExists(t, link)
	requireMissing(t, filepath.Join(dir, "link"))
}

func TestModifiedArchiveIsPreserved(t *testing.T) {
	dir := t.TempDir()
	archive := filepath.Join(dir, "archive.zip")
	writeFile(t, archive, "original")

	e := extractor{
		run: func(path, _ string) error {
			return os.WriteFile(path, []byte("modified content"), 0o600)
		},
		remove: func(string) error {
			t.Fatal("modified archive must not be deleted")
			return nil
		},
	}

	if err := e.extractAll(t.Context(), []string{archive}); err == nil {
		t.Fatal("expected an archive change error")
	}
	requireExists(t, archive)
}

func TestReplacedArchiveIsPreserved(t *testing.T) {
	dir := t.TempDir()
	archive := filepath.Join(dir, "archive.zip")
	backup := filepath.Join(dir, "saved-original.zip")
	writeFile(t, archive, "original")
	before, err := os.Stat(archive)
	if err != nil {
		t.Fatal(err)
	}

	e := extractor{
		run: func(path, _ string) error {
			if err := os.Rename(path, backup); err != nil {
				return err
			}
			// Same size and modification time, but a different file ID.
			if err := os.WriteFile(path, []byte("replaced"), 0o600); err != nil {
				return err
			}
			return os.Chtimes(path, before.ModTime(), before.ModTime())
		},
		remove: func(string) error {
			t.Fatal("replacement file must not be deleted")
			return nil
		},
	}

	if err := e.extractAll(t.Context(), []string{archive}); err == nil ||
		!strings.Contains(err.Error(), "archive changed") {
		t.Fatalf("expected an archive change error, got %v", err)
	}
	requireExists(t, archive)
	requireExists(t, backup)
}

func TestMissingDestinationAfterSuccess(t *testing.T) {
	dir := t.TempDir()
	archive := filepath.Join(dir, "archive.zip")
	writeFile(t, archive, "original")

	e := extractor{
		run: func(_, output string) error {
			return os.Remove(output)
		},
		remove: func(string) error {
			t.Fatal("archive must not be deleted without an output directory")
			return nil
		},
	}

	if err := e.extractAll(t.Context(), []string{archive}); err == nil {
		t.Fatal("expected verification error")
	}

	requireExists(t, archive)
}

func TestRemovalFailureStopsProcessing(t *testing.T) {
	dir := t.TempDir()
	first := filepath.Join(dir, "first.zip")
	second := filepath.Join(dir, "second.zip")
	writeFile(t, first, "first")
	writeFile(t, second, "second")
	calls := 0

	e := extractor{
		run: func(string, string) error {
			calls++
			return nil
		},
		remove: func(string) error {
			return errors.New("permission denied")
		},
	}

	if err := e.extractAll(t.Context(), []string{first, second}); err == nil {
		t.Fatal("expected a removal error")
	}
	if calls != 1 {
		t.Fatalf("run called %d times, want 1", calls)
	}
	requireExists(t, first)
	requireExists(t, second)
	requireMissing(t, filepath.Join(dir, "second"))
}

func TestLiteralArchivePaths(t *testing.T) {
	dir := t.TempDir()
	archive := filepath.Join(dir, "[a].zip")
	other := filepath.Join(dir, "a.zip")
	writeFile(t, archive, "archive")
	writeFile(t, other, "other")
	var calls []string
	e := extractor{
		run: func(path, _ string) error {
			calls = append(calls, path)
			return nil
		},
		remove: os.Remove,
	}
	for _, pattern := range []string{"*.zip", "?.zip"} {
		if err := e.extractAll(t.Context(), []string{filepath.Join(dir, pattern), other}); err == nil {
			t.Fatal("expected an error for a literal wildcard")
		}
	}
	if len(calls) != 0 {
		t.Fatalf("unexpected wildcard expansion: %q", calls)
	}
	if err := e.extractAll(t.Context(), []string{archive}); err != nil {
		t.Fatal(err)
	}
	requireMissing(t, archive)
	requireExists(t, filepath.Join(dir, "[a]"))
	requireExists(t, other)
}

func TestCancellationDuringExtraction(t *testing.T) {
	for _, partial := range []bool{false, true} {
		t.Run(fmt.Sprint(partial), func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			dir := t.TempDir()
			first := filepath.Join(dir, "first.zip")
			second := filepath.Join(dir, "second.zip")
			writeFile(t, first, "original")
			writeFile(t, second, "next")
			e := extractor{
				run: func(path, output string) error {
					if path != first {
						t.Fatal("unexpected subsequent extraction")
					}
					if partial {
						writeFile(t, filepath.Join(output, "partial"), "data")
					}
					cancel()
					return nil // Simulate a successful child exit racing with cancellation.
				},
				remove: os.Remove,
			}
			if err := e.extractAll(ctx, []string{first, second}); !errors.Is(err, context.Canceled) {
				t.Fatalf("expected cancellation, got %v", err)
			}
			requireExists(t, first)
			requireExists(t, second)
			requireMissing(t, filepath.Join(dir, "second"))
			if partial {
				requireExists(t, filepath.Join(dir, "first", "partial"))
			} else {
				requireMissing(t, filepath.Join(dir, "first"))
			}
		})
	}
}

func TestCanceledBeforeExtraction(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	dir := t.TempDir()
	archive := filepath.Join(dir, "archive.zip")
	writeFile(t, archive, "original")
	e := extractor{run: func(_, _ string) error {
		t.Fatal("unexpected extraction")
		return nil
	}, remove: os.Remove}
	if err := e.extractAll(ctx, []string{archive}); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
	requireExists(t, archive)
	requireMissing(t, filepath.Join(dir, "archive"))
}

func TestMultipleArchivesStopOnFailure(t *testing.T) {
	dir := t.TempDir()
	first := filepath.Join(dir, "first.zip")
	second := filepath.Join(dir, "second.7z")
	third := filepath.Join(dir, "third.tar")
	for _, archive := range []string{first, second, third} {
		writeFile(t, archive, "archive")
	}

	var calls []string
	e := extractor{
		run: func(path, _ string) error {
			calls = append(calls, path)
			if path == second {
				return errors.New("extraction failed")
			}
			return nil
		},
		remove: os.Remove,
	}

	if err := e.extractAll(t.Context(), []string{first, second, third}); err == nil {
		t.Fatal("expected an extraction error")
	}
	if want := []string{first, second}; !reflect.DeepEqual(calls, want) {
		t.Fatalf("run called for %q, want %q", calls, want)
	}

	requireMissing(t, first)
	requireExists(t, filepath.Join(dir, "first"))
	requireExists(t, second)
	requireMissing(t, filepath.Join(dir, "second"))
	requireExists(t, third)
	requireMissing(t, filepath.Join(dir, "third"))
}
