package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestRunDuplicateReport(t *testing.T) {
	base := t.TempDir()
	if err := os.Mkdir(filepath.Join(base, "nested"), 0700); err != nil {
		t.Fatal(err)
	}
	a := filepath.Join(base, "a\n\"\\\xff")
	b := filepath.Join(base, "nested", "b")
	alias := filepath.Join(base, "z")
	for _, path := range []string{a, b} {
		if err := os.WriteFile(path, []byte("same"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Link(a, alias); err != nil {
		t.Fatal(err)
	}
	root := mustRoot(t, base)
	ma, err := metadataAt(root, filepath.Base(a))
	if err != nil {
		t.Fatal(err)
	}
	mbFile, err := os.Open(b)
	if err != nil {
		t.Fatal(err)
	}
	mb, err := descriptorMetadata(mbFile)
	closeErr := mbFile.Close()
	if err != nil || closeErr != nil {
		t.Fatalf("%v %v", err, closeErr)
	}
	var out, diagnostic bytes.Buffer
	if status := run([]string{"--bytes", base}, &out, &diagnostic); status != 0 || diagnostic.Len() != 0 {
		t.Fatalf("status=%d diagnostic=%q", status, diagnostic.String())
	}
	want := fmt.Sprintf("Duplicate group 1 — 2 copies\n  File: %s [retain]\n    Logical: 4 bytes; allocated: %d bytes\n    Hard link: %s\n  File: %s\n    Logical: 4 bytes; allocated: %d bytes\n  Potentially recoverable: logical 4 bytes; allocated %d bytes\n\nTotal potentially recoverable: logical 4 bytes; allocated %d bytes\n%sScan complete.\n", strconv.Quote(a), ma.allocated, strconv.Quote(alias), strconv.Quote(b), mb.allocated, mb.allocated, mb.allocated, reportCaveat)
	if out.String() != want {
		t.Fatalf("got:\n%s\nwant:\n%s", out.String(), want)
	}
}

func TestRunEmptyUniqueAndHardLinks(t *testing.T) {
	for _, prefix := range [][]string{nil, {"-b"}, {"--bytes"}} {
		t.Run(fmt.Sprint(prefix), func(t *testing.T) {

			for _, fixture := range []string{"empty", "unique", "hard-links"} {
				t.Run(fixture, func(t *testing.T) {
					base := t.TempDir()
					if fixture != "empty" {
						writeFixture(t, filepath.Join(base, "a"))
					}
					if fixture == "hard-links" {
						if err := os.Link(filepath.Join(base, "a"), filepath.Join(base, "b")); err != nil {
							t.Fatal(err)
						}
					}
					var out, diagnostic bytes.Buffer
					if status := run(append(append([]string{}, prefix...), base), &out, &diagnostic); status != 0 || diagnostic.Len() != 0 {
						t.Fatalf("%d %q", status, diagnostic.String())
					}
					want := "No duplicate files found.\nTotal potentially recoverable: logical 0 bytes; allocated 0 bytes\n" + reportCaveat + "Scan complete.\n"
					if len(prefix) == 0 {
						want = strings.ReplaceAll(want, "0 bytes", "0 B")
					}
					if out.String() != want {
						t.Fatal(out.String())
					}
				})
			}

		})
	}
}

func TestRunIncompletePermissions(t *testing.T) {
	for _, prefix := range [][]string{nil, {"-b"}, {"--bytes"}} {
		t.Run(fmt.Sprint(prefix), func(t *testing.T) {

			if os.Geteuid() == 0 {
				t.Skip("requires an unprivileged account; root bypasses mode restrictions")
			}
			base := t.TempDir()
			for _, name := range []string{"a", "b", "unreadable\n\xff"} {
				writeFixture(t, filepath.Join(base, name))
			}
			blocked := filepath.Join(base, "unreadable\n\xff")
			if err := os.Chmod(blocked, 0); err != nil {
				t.Fatal(err)
			}
			locked := filepath.Join(base, "locked\n")
			if err := os.Mkdir(locked, 0); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := os.Chmod(blocked, 0600); err != nil {
					t.Error(err)
				}
				if err := os.Chmod(locked, 0700); err != nil {
					t.Error(err)
				}
			})
			var out, diagnostic bytes.Buffer
			if status := run(append(append([]string{}, prefix...), base), &out, &diagnostic); status != 1 {
				t.Fatal(status)
			}
			if !strings.Contains(out.String(), "— 2 copies") || !strings.HasSuffix(out.String(), "Scan incomplete; results cover successfully validated files only.\n") {
				t.Fatal(out.String())
			}
			if strings.Count(diagnostic.String(), "\n") != 2 || !strings.Contains(diagnostic.String(), strconv.Quote(blocked)) || !strings.Contains(diagnostic.String(), strconv.Quote(locked)) {
				t.Fatalf("%q", diagnostic.String())
			}
			out.Reset()
			if status := run(append(append([]string{}, prefix...), base), &out, failingWriter{}); status != 1 || out.Len() != 0 {
				t.Fatalf("status=%d out=%q", status, out.String())
			}

		})
	}
}

func TestRunReportWriteFailure(t *testing.T) {
	for _, prefix := range [][]string{nil, {"-b"}, {"--bytes"}} {
		t.Run(fmt.Sprint(prefix), func(t *testing.T) {

			for _, w := range []io.Writer{failingWriter{}, shortWriter{}} {
				var diagnostic bytes.Buffer
				if status := run(append(append([]string{}, prefix...), t.TempDir()), w, &diagnostic); status != 1 || !strings.Contains(diagnostic.String(), "write report:") {
					t.Fatalf("status=%d diagnostic=%q", status, diagnostic.String())
				}
			}
			if status := run(append(append([]string{}, prefix...), t.TempDir()), failingWriter{}, failingWriter{}); status != 1 {
				t.Fatal(status)
			}

		})
	}
}

func TestRunHyphenDirectory(t *testing.T) {
	base := t.TempDir()
	t.Chdir(base)
	if err := os.Mkdir("-directory", 0700); err != nil {
		t.Fatal(err)
	}
	var out, diagnostic bytes.Buffer
	if status := run([]string{"--", "-directory"}, &out, &diagnostic); status != 0 || diagnostic.Len() != 0 || !strings.HasSuffix(out.String(), "Scan complete.\n") {
		t.Fatalf("%d %q %q", status, out.String(), diagnostic.String())
	}
}
