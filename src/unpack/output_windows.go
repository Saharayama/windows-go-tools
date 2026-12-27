package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

func openOutputDirectory(path string) (*os.File, error) {
	return openDirectoryHandle(path, 0)
}

// Match os.Mkdir's long-path handling for absolute, cleaned output paths.
func directoryPath(path string) (string, error) {
	if !filepath.IsAbs(path) {
		return "", errors.New("expected an absolute output path")
	}
	if len(path) < 248 || strings.HasPrefix(path, `\\?\`) ||
		strings.HasPrefix(path, `\\.\`) || strings.HasPrefix(path, `\??\`) {
		return path, nil
	}
	full, err := syscall.FullPath(path)
	if err != nil {
		return "", err
	}
	if strings.HasPrefix(full, `\\`) {
		return `\\?\UNC\` + full[2:], nil
	}
	return `\\?\` + full, nil
}

func openDirectoryHandle(path string, access uint32) (*os.File, error) {
	full, err := directoryPath(path)
	if err != nil {
		return nil, err
	}
	name, err := syscall.UTF16PtrFromString(full)
	if err != nil {
		return nil, err
	}
	handle, err := syscall.CreateFile(name, access,
		syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE,
		nil, syscall.OPEN_EXISTING,
		syscall.FILE_FLAG_BACKUP_SEMANTICS|syscall.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return nil, err
	}
	var info syscall.ByHandleFileInformation
	if err := syscall.GetFileInformationByHandle(handle, &info); err != nil {
		syscall.CloseHandle(handle)
		return nil, err
	}
	if info.FileAttributes&syscall.FILE_ATTRIBUTE_DIRECTORY == 0 ||
		info.FileAttributes&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0 ||
		(info.FileIndexHigh == 0 && info.FileIndexLow == 0) {
		syscall.CloseHandle(handle)
		return nil, errors.New("cannot identify a plain directory")
	}
	return os.NewFile(uintptr(handle), path), nil
}

func removeEmptyOutput(path string, original os.FileInfo) error {
	const deleteAccess = 0x00010000
	dir, err := openDirectoryHandle(path, deleteAccess)
	if err != nil {
		return err
	}
	defer dir.Close()
	current, err := dir.Stat()
	if err != nil {
		return err
	}
	if !os.SameFile(original, current) {
		return nil
	}

	// Windows refuses to delete a non-empty directory. Apply the disposition
	// to the verified handle so a path replacement cannot redirect deletion.
	const fileDispositionInfo = 4
	deleteFile := byte(1)
	setInfo := syscall.NewLazyDLL("kernel32.dll").NewProc("SetFileInformationByHandle")
	if err := setInfo.Find(); err != nil {
		return err
	}
	result, _, err := setInfo.Call(dir.Fd(), fileDispositionInfo, uintptr(unsafe.Pointer(&deleteFile)), unsafe.Sizeof(deleteFile))
	if result == 0 && !errors.Is(err, syscall.ERROR_DIR_NOT_EMPTY) {
		return os.NewSyscallError("SetFileInformationByHandle", err)
	}
	return nil
}
