//go:build unix

package main

import (
	"errors"
	"os"
	"syscall"
)

func openOutputDirectory(path string) (*os.File, error) {
	return os.Open(path)
}

func removeEmptyOutput(path string, original os.FileInfo) error {
	current, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !current.IsDir() || !os.SameFile(original, current) {
		return nil
	}
	err = syscall.Rmdir(path)
	if errors.Is(err, syscall.ENOTEMPTY) || errors.Is(err, syscall.EEXIST) {
		return nil
	}
	return err
}
