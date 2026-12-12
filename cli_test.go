package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestRunHelp(t *testing.T) {
	for _, arg := range []string{"-h", "--help"} {
		t.Run(arg, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if status := run([]string{arg}, &stdout, &stderr); status != 0 {
				t.Fatalf("status = %d, want 0", status)
			}
			if !strings.HasPrefix(stdout.String(), "Usage: dupfind [--] <directory>\n") {
				t.Errorf("help lacks invocation: %q", stdout.String())
			}
			if !strings.Contains(stdout.String(), "scanning is not implemented yet") {
				t.Errorf("help lacks development limitation: %q", stdout.String())
			}
			if stderr.Len() != 0 {
				t.Errorf("unexpected stderr: %q", stderr.String())
			}
		})
	}
}

func TestRunDevelopmentFailure(t *testing.T) {
	// These cases describe the Stage 1 scaffold, not the final CLI syntax rules.
	tests := []struct {
		name string
		args []string
	}{
		{"no arguments", nil},
		{"directory", []string{t.TempDir()}},
		{"unknown flag", []string{"--unknown"}},
		{"help with directory", []string{"--help", "directory"}},
		{"short help with directory", []string{"-h", "directory"}},
		{"help after separator", []string{"--", "--help"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if status := run(tt.args, &stdout, &stderr); status != 1 {
				t.Fatalf("status = %d, want 1", status)
			}
			if stdout.Len() != 0 {
				t.Errorf("unexpected report on stdout: %q", stdout.String())
			}
			const want = "dupfind: development build: scanning is not implemented yet\n"
			if stderr.String() != want {
				t.Errorf("stderr = %q, want %q", stderr.String(), want)
			}
		})
	}
}

// failingWriter simulates an unavailable output stream without changing real
// process descriptors or relying on filesystem permissions.
type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("output unavailable")
}

func TestRunHelpWriteFailure(t *testing.T) {
	var stderr bytes.Buffer
	if status := run([]string{"--help"}, failingWriter{}, &stderr); status != 1 {
		t.Fatalf("status = %d, want 1", status)
	}
	if want := "dupfind: write help: output unavailable\n"; stderr.String() != want {
		t.Errorf("stderr = %q, want %q", stderr.String(), want)
	}
}

func TestRunDiagnosticWriteFailure(t *testing.T) {
	for _, args := range [][]string{nil, {"--help"}} {
		if status := run(args, failingWriter{}, failingWriter{}); status != 1 {
			t.Errorf("run(%q) status = %d, want 1", args, status)
		}
	}
}
