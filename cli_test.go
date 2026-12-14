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
			if !strings.HasPrefix(stdout.String(), "Usage: dupfind [-b | --bytes] [--] <directory>\n") {
				t.Errorf("help lacks invocation: %q", stdout.String())
			}
			if strings.Contains(stdout.String(), "Development") {
				t.Errorf("help contains stale development limitation: %q", stdout.String())
			}
			if stderr.Len() != 0 {
				t.Errorf("unexpected stderr: %q", stderr.String())
			}
		})
	}
}

// TestArgumentGrammar checks parsing and orchestration together so syntax errors
// cannot accidentally reach root validation or the report stream. Valid syntax
// is checked independently of filesystem existence; root tests cover orchestration.
func TestArgumentGrammar(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		directory string
		status    int
	}{
		{"no arguments", nil, "", 2},
		{"extra arguments", []string{"a", "b"}, "", 2},
		{"unknown flag", []string{"--unknown"}, "", 2},
		{"short unknown flag", []string{"-x"}, "", 2},
		{"help with directory", []string{"--help", "directory"}, "", 2},
		{"short help with directory", []string{"-h", "directory"}, "", 2},
		{"help after directory", []string{"directory", "--help"}, "", 2},
		{"both help flags", []string{"-h", "--help"}, "", 2},
		{"separator only", []string{"--"}, "", 2},
		{"extra after separator", []string{"--", "a", "b"}, "", 2},
		{"separator after directory", []string{"directory", "--"}, "", 2},
		{"bare hyphen", []string{"-"}, "", 2},
		{"relative", []string{"directory"}, "directory", 1},
		{"absolute", []string{"/synthetic/missing"}, "/synthetic/missing", 1},
		{"separator", []string{"--", "directory"}, "directory", 1},
		{"hyphen directory", []string{"--", "-directory"}, "-directory", 1},
		{"help directory", []string{"--", "--help"}, "--help", 1},
		{"short help directory", []string{"--", "-h"}, "-h", 1},
		{"separator directory", []string{"--", "--"}, "--", 1},
		{"hyphen after separator", []string{"--", "-"}, "-", 1},
		{"unmodified components", []string{"link/../directory/"}, "link/../directory/", 1},
		{"unusual directory", []string{"a\n\"\\b"}, "a\n\"\\b", 1},
		// Empty strings pass syntax parsing; root validation rejects them.
		{"empty directory", []string{""}, "", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			options, err := parseArgs(tt.args)
			if options.directory != tt.directory || options.action != actionScan || (err != nil) != (tt.status == 2) {
				t.Fatalf("parseArgs(%q) = (%+v, %v)", tt.args, options, err)
			}
			if tt.status != 2 {
				return
			}
			var stdout, stderr bytes.Buffer
			if status := run(tt.args, &stdout, &stderr); status != tt.status {
				t.Fatalf("status = %d, want %d", status, tt.status)
			}
			if stdout.Len() != 0 {
				t.Errorf("unexpected stdout: %q", stdout.String())
			}
			want := "dupfind: " + err.Error() + "\n" + usage
			if stderr.String() != want {
				t.Errorf("stderr = %q, want %q", stderr.String(), want)
			}
		})
	}
}

func TestParseArgsHelp(t *testing.T) {
	for _, arg := range []string{"-h", "--help"} {
		options, err := parseArgs([]string{arg})
		if options.directory != "" || options.action != actionHelp || err != nil {
			t.Errorf("parseArgs(%q) = (%+v, %v)", arg, options, err)
		}
	}
}

func TestRunQuotesInvalidOption(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if status := run([]string{"-bad\n\"\\flag"}, &stdout, &stderr); status != 2 {
		t.Fatalf("status = %d, want 2", status)
	}
	diagnostic, _, _ := strings.Cut(stderr.String(), "\n")
	if !strings.Contains(diagnostic, `"-bad\n\"\\flag"`) {
		t.Errorf("diagnostic does not safely quote argument: %q", diagnostic)
	}
	if stdout.Len() != 0 || !strings.HasSuffix(stderr.String(), "\n"+usage) {
		t.Errorf("unexpected streams: stdout=%q stderr=%q", stdout.String(), stderr.String())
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
	for _, args := range [][]string{nil, {"directory"}, {"--help"}} {
		if status := run(args, failingWriter{}, failingWriter{}); status != 1 {
			t.Errorf("run(%q) status = %d, want 1", args, status)
		}
	}
}
