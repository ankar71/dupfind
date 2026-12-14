package main

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestVersionArguments(t *testing.T) {
	for _, arg := range []string{"-v", "--version"} {
		options, err := parseArgs([]string{arg})
		if err != nil || options.action != actionVersion || options.directory != "" {
			t.Fatalf("%q: %+v, %v", arg, options, err)
		}
		var out, diagnostic bytes.Buffer
		if status := run([]string{arg}, &out, &diagnostic); status != 0 || out.String() != "dupfind dev\n" || diagnostic.Len() != 0 {
			t.Fatalf("%q: status=%d stdout=%q stderr=%q", arg, status, out.String(), diagnostic.String())
		}
	}
	for _, args := range [][]string{{"-v", "--version"}, {"-v", "-v"}, {"--version", "root"}, {"root", "-v"}, {"--help", "-v"}, {"-v", "-h"}, {"--bytes", "-v"}, {"-v", "-b"}, {"--version=dev"}, {"-vh"}} {
		var out, diagnostic bytes.Buffer
		if status := run(args, &out, &diagnostic); status != 2 || out.Len() != 0 || !strings.Contains(diagnostic.String(), usage) {
			t.Fatalf("%q: status=%d stdout=%q stderr=%q", args, status, out.String(), diagnostic.String())
		}
	}
	for _, name := range []string{"-v", "--version"} {
		options, err := parseArgs([]string{"--", name})
		if err != nil || options.action != actionScan || options.directory != name {
			t.Fatalf("literal %q: %+v, %v", name, options, err)
		}
	}
}

func TestVersionWriteFailures(t *testing.T) {
	for _, writer := range []io.Writer{failingWriter{}, shortWriter{}} {
		var diagnostic bytes.Buffer
		if status := run([]string{"--version"}, writer, &diagnostic); status != 1 || !strings.Contains(diagnostic.String(), "write version:") {
			t.Fatalf("status=%d stderr=%q", status, diagnostic.String())
		}
		if status := run([]string{"-v"}, writer, failingWriter{}); status != 1 {
			t.Fatalf("failed diagnostic status=%d", status)
		}
	}
}

// TestVersionExecutable checks linker injection and standalone dispatch with no
// Git on PATH and an inaccessible working directory. Scanning that directory
// would fail; informational output must not attempt root access or discovery.
func TestVersionExecutable(t *testing.T) {
	for _, release := range []bool{false, true} {
		name := "development"
		expected := "dev"
		if release {
			name, expected = "release", "v0.2.0"
		}
		t.Run(name, func(t *testing.T) {
			binary := filepath.Join(t.TempDir(), "dupfind")
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			defer cancel()
			args := []string{"build", "-o", binary}
			if release {
				args = append(args, "-ldflags", "-X main.version=v0.2.0")
			}
			args = append(args, ".")
			if out, err := exec.CommandContext(ctx, "go", args...).CombinedOutput(); err != nil {
				t.Fatalf("build: %v\n%s", err, out)
			}
			base := t.TempDir()
			locked := filepath.Join(base, "locked")
			if err := os.Mkdir(locked, 0100); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := os.Chmod(locked, 0700); err != nil {
					t.Error(err)
				}
			})
			for _, alias := range []string{"-v", "--version"} {
				cmd := exec.CommandContext(ctx, binary, alias)
				cmd.Dir = locked
				cmd.Env = []string{"PATH=" + filepath.Join(base, "no-helpers")}
				var out, diagnostic bytes.Buffer
				cmd.Stdout, cmd.Stderr = &out, &diagnostic
				if err := cmd.Run(); err != nil || out.String() != "dupfind "+expected+"\n" || diagnostic.Len() != 0 {
					t.Fatalf("%s: err=%v stdout=%q stderr=%q", alias, err, out.String(), diagnostic.String())
				}
			}
		})
	}
}
