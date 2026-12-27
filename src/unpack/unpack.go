package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type extractor struct {
	run    func(archivePath, outputDir string) error
	remove func(path string) error
}

func (e extractor) extractAll(ctx context.Context, paths []string) error {
	if len(paths) == 0 {
		return errors.New("no archives specified")
	}

	for _, path := range paths {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := e.extractOne(ctx, path); err != nil {
			return err
		}
	}

	return ctx.Err()
}

func (e extractor) extractOne(ctx context.Context, path string) error {
	if path == "" {
		return errors.New("empty archive path")
	}

	archivePath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("resolve archive path %q: %w", path, err)
	}

	outputDir, err := outputPath(archivePath)
	if err != nil {
		return err
	}

	before, err := snapshotArchive(archivePath)
	if err != nil {
		return fmt.Errorf("cannot read archive %q: %w", archivePath, err)
	}

	// Mkdir reserves the destination in one operation. It never reuses
	// an existing directory, file, or symbolic link.
	if err := os.Mkdir(outputDir, 0o755); err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("output already exists: %q", outputDir)
		}
		return fmt.Errorf("cannot create output directory %q: %w", outputDir, err)
	}

	// Keep the original directory open so its file ID cannot be reused.
	dir, err := openOutputDirectory(outputDir)
	if err != nil {
		return fmt.Errorf("cannot open output directory %q: %w", outputDir, err)
	}
	defer dir.Close()
	original, err := dir.Stat()
	if err != nil {
		return fmt.Errorf("cannot identify output directory %q: %w", outputDir, err)
	}
	if !original.IsDir() {
		return fmt.Errorf("output is no longer a directory: %q", outputDir)
	}

	// Run waits for the child even when cancellation terminates it.
	err = context.Cause(ctx)
	if err == nil {
		err = e.run(archivePath, outputDir)
		if cause := context.Cause(ctx); cause != nil && !errors.Is(err, cause) {
			err = errors.Join(err, cause)
		}
	}
	if err != nil {
		return extractionError(outputDir, original, fmt.Errorf("cannot extract %q: %w", archivePath, err))
	}

	// Verify the destination before deleting the source.
	outputInfo, err := os.Lstat(outputDir)
	if err != nil {
		return fmt.Errorf("cannot verify output directory %q: %w", outputDir, err)
	}
	if !outputInfo.IsDir() || !os.SameFile(original, outputInfo) {
		return fmt.Errorf("output directory changed during extraction: %q", outputDir)
	}

	// Capture the file identity from an open handle, rather than depending
	// on a path-based FileInfo whose ID may be fetched later on Windows.
	after, err := snapshotArchive(archivePath)
	if err != nil {
		return fmt.Errorf("cannot verify archive before deletion %q: %w", archivePath, err)
	}
	if !os.SameFile(before, after) ||
		before.Size() != after.Size() ||
		!before.ModTime().Equal(after.ModTime()) {
		return fmt.Errorf("archive changed during extraction; not deleting %q", archivePath)
	}

	if err := context.Cause(ctx); err != nil {
		return extractionError(outputDir, original, err)
	}
	if err := e.remove(archivePath); err != nil {
		return fmt.Errorf("extraction succeeded but cannot delete archive %q: %w", archivePath, err)
	}

	return nil
}

func extractionError(outputDir string, original os.FileInfo, failure error) error {
	if err := removeEmptyOutput(outputDir, original); err != nil {
		return errors.Join(failure, fmt.Errorf("cannot clean up output directory %q: %w", outputDir, err))
	}
	return failure
}

func outputPath(archivePath string) (string, error) {
	name := filepath.Base(archivePath)
	ext := filepath.Ext(name)

	switch strings.ToLower(ext) {
	case ".zip", ".7z", ".gz", ".tar", ".zst":
	default:
		return "", fmt.Errorf("unsupported archive: %q", archivePath)
	}

	stem := strings.TrimSuffix(name, ext)

	// Reject empty names and names that Windows could normalize to a
	// different path by removing trailing dots or spaces.
	if stem == "" || strings.HasSuffix(stem, ".") || strings.HasSuffix(stem, " ") {
		return "", fmt.Errorf("invalid output directory name for archive %q", archivePath)
	}

	return filepath.Join(filepath.Dir(archivePath), stem), nil
}

func snapshotArchive(path string) (os.FileInfo, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("not a regular file")
	}

	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	opened, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !opened.Mode().IsRegular() || !os.SameFile(info, opened) {
		return nil, errors.New("archive changed while opening")
	}

	return opened, nil
}

func sevenZipArgs(archivePath, outputDir string) []string {
	return []string{
		"x",
		"-spd",
		"-o" + outputDir,
		"--",
		archivePath,
	}
}
