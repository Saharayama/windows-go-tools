package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"syscall"
)

const (
	localKey  = "SOFTWARE\\Microsoft\\Windows\\CurrentVersion\\AppModelUnlock"
	policyKey = "SOFTWARE\\Policies\\Microsoft\\Windows\\Appx"
	valueName = "AllowDevelopmentWithoutDevLicense"
)

type registryValue struct {
	kind uint32
	size uint32
	data [4]byte
}

func currentState() (state, error) {
	return readState(queryValue)
}

func readState(query func(string) (registryValue, error)) (state, error) {
	for _, key := range []string{policyKey, localKey} {
		value, err := query(key)
		if errors.Is(err, syscall.ERROR_FILE_NOT_FOUND) {
			continue
		}
		if err != nil {
			return state{}, fmt.Errorf("read HKLM\\%s\\%s: %w", key, valueName, err)
		}
		number := binary.LittleEndian.Uint32(value.data[:])
		if value.kind != syscall.REG_DWORD || value.size != 4 || number > 1 {
			return state{}, fmt.Errorf("invalid HKLM\\%s\\%s: expected REG_DWORD 0 or 1", key, valueName)
		}
		return state{enabled: number == 1, configured: true, managed: key == policyKey}, nil
	}
	return state{}, nil
}

func queryValue(key string) (registryValue, error) {
	var handle syscall.Handle
	var value registryValue
	err := syscall.RegOpenKeyEx(syscall.HKEY_LOCAL_MACHINE, syscall.StringToUTF16Ptr(key),
		0, syscall.KEY_QUERY_VALUE|syscall.KEY_WOW64_64KEY, &handle)
	if err != nil {
		return value, err
	}
	defer syscall.RegCloseKey(handle)

	value.size = uint32(len(value.data))
	err = syscall.RegQueryValueEx(handle, syscall.StringToUTF16Ptr(valueName), nil,
		&value.kind, &value.data[0], &value.size)
	return value, err
}
