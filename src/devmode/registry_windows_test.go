package main

import (
	"errors"
	"syscall"
	"testing"
)

func TestReadState(t *testing.T) {
	off := registryValue{kind: syscall.REG_DWORD, size: 4}
	on := off
	on.data[0] = 1
	for _, tt := range []struct {
		name      string
		values    map[string]registryValue
		failKey   string
		want      state
		wantError bool
	}{
		{name: "missing", want: state{}},
		{name: "local off", values: map[string]registryValue{localKey: off}, want: state{configured: true}},
		{name: "local on", values: map[string]registryValue{localKey: on}, want: state{configured: true, enabled: true}},
		{name: "policy off", values: map[string]registryValue{policyKey: off, localKey: on}, want: state{configured: true, managed: true}},
		{name: "policy on", values: map[string]registryValue{policyKey: on}, want: state{configured: true, managed: true, enabled: true}},
		{name: "local denied", failKey: localKey, wantError: true},
		{name: "policy denied", failKey: policyKey, wantError: true},
		{name: "wrong type", values: map[string]registryValue{localKey: {kind: syscall.REG_SZ, size: 4}}, wantError: true},
		{name: "wrong size", values: map[string]registryValue{localKey: {kind: syscall.REG_DWORD, size: 2}}, wantError: true},
		{name: "invalid number", values: map[string]registryValue{localKey: {kind: syscall.REG_DWORD, size: 4, data: [4]byte{2}}}, wantError: true},
		{name: "invalid policy", values: map[string]registryValue{policyKey: {kind: syscall.REG_SZ}}, wantError: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := readState(func(key string) (registryValue, error) {
				if key == tt.failKey {
					return registryValue{}, syscall.ERROR_ACCESS_DENIED
				}
				value, ok := tt.values[key]
				if !ok {
					return registryValue{}, syscall.ERROR_FILE_NOT_FOUND
				}
				return value, nil
			})
			if got != tt.want || (err != nil) != tt.wantError {
				t.Fatalf("readState() = (%+v, %v), want %+v, error=%t", got, err, tt.want, tt.wantError)
			}
			if tt.failKey != "" && !errors.Is(err, syscall.ERROR_ACCESS_DENIED) {
				t.Fatalf("expected access denied, got %v", err)
			}
		})
	}
}
