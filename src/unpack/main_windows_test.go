package main

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	for _, tc := range []struct {
		name    string
		args    []string
		paths   []string
		failure bool
		input   string
		pause   bool
	}{
		{"success", []string{"--pause-on-error", "a.zip"}, []string{"a.zip"}, false, "unused", false},
		{"default error", []string{"a.zip"}, []string{"a.zip"}, true, "unused", false},
		{"pause", []string{"--pause-on-error", "a.zip"}, []string{"a.zip"}, true, "\r\n", true},
		{"cancel", []string{"--pause-on-error", "a.zip"}, []string{"a.zip"}, true, "\n", true},
		{"EOF", []string{"--pause-on-error", "a.zip"}, []string{"a.zip"}, true, "", true},
		{"invalid option", []string{"--pause-on-error", "--unknown"}, nil, true, "\n", true},
		{"help", []string{"--pause-on-error", "--help"}, nil, false, "unused", false},
		{"end of options", []string{"--", "-a.zip", "--help"}, []string{"-a.zip", "--help"}, false, "unused", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stdin := strings.NewReader(tc.input)
			var stdout, stderr bytes.Buffer
			var called bool
			code := run(tc.args, stdin, &stdout, &stderr, func(_ context.Context, paths []string) error {
				called = true
				if !slices.Equal(paths, tc.paths) {
					t.Fatalf("paths = %q, want %q", paths, tc.paths)
				}
				if tc.name == "cancel" {
					return context.Canceled
				}
				if tc.failure {
					return errors.New("extraction failed")
				}
				return nil
			})
			if called != (tc.paths != nil) || code < 0 || code > 1 || (code == 1) != tc.failure {
				t.Fatalf("extract called = %v, exit code = %d", called, code)
			}
			if tc.name == "help" && !strings.Contains(stdout.String(), "Usage:") {
				t.Fatal("missing usage")
			}
			prompts := strings.Count(stderr.String(), "Press Enter")
			if tc.pause {
				if prompts != 1 || stdin.Len() != 0 {
					t.Fatalf("prompts = %d, remaining input = %d", prompts, stdin.Len())
				}
			} else if prompts != 0 || stdin.Len() != len(tc.input) {
				t.Fatal("unexpected pause")
			}
		})
	}
}
