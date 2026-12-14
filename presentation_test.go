package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestByteArgumentGrammar(t *testing.T) {
	for _, args := range [][]string{
		{"-b", "root"}, {"--bytes", "root"}, {"-b", "--bytes", "-b", "root"},
		{"-b", "--", "root"}, {"--bytes", "--", "-b"}, {"-b", "--", "--help"},
		{"-b", "--", "--version"}, {"--bytes", "--", "--"},
	} {
		options, err := parseArgs(args)
		if err != nil || options.action != actionScan || !options.bytes || options.directory != args[len(args)-1] {
			t.Fatalf("%q: %+v, %v", args, options, err)
		}
	}
	for _, args := range [][]string{
		{"-b"}, {"--bytes"}, {"-b", "--"}, {"-b", "--bytes"}, {"root", "-b"},
		{"root", "--bytes"}, {"-b", "root", "--bytes"}, {"-b", "a", "b"},
		{"--", "-b", "root"}, {"-b", "--help"}, {"--help", "-b"},
		{"--bytes", "--version"}, {"--version", "--bytes"}, {"-bh", "root"},
		{"-bb", "root"}, {"--bytes=true", "root"}, {"-b=true", "root"}, {"-x", "root"},
	} {
		var out, diagnostic bytes.Buffer
		if status := run(args, &out, &diagnostic); status != 2 || out.Len() != 0 || !strings.Contains(diagnostic.String(), usage) {
			t.Fatalf("%q: status=%d stdout=%q stderr=%q", args, status, out.String(), diagnostic.String())
		}
	}
}

func TestLiteralOptionDirectories(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, name := range []string{"-b", "--bytes", "-v", "--version", "-h", "--help", "--"} {
		if err := os.Mkdir(name, 0700); err != nil {
			t.Fatal(err)
		}
		for _, prefix := range [][]string{{"--"}, {"-b", "--"}, {"--bytes", "--"}} {
			args := append(append([]string{}, prefix...), name)
			var out, diagnostic bytes.Buffer
			if status := run(args, &out, &diagnostic); status != 0 || diagnostic.Len() != 0 || !strings.Contains(out.String(), "No duplicate files found.") {
				t.Fatalf("%q: status=%d stdout=%q stderr=%q", args, status, out.String(), diagnostic.String())
			}
		}
	}
}

func TestDefaultReportExample(t *testing.T) {
	r, err := buildReport([][]*fileRecord{{reportFile(8192, 8192, 1, "/data/c.bin"), reportFile(8192, 4096, 1, "/data/b.bin"), reportFile(8192, 8192, 1, "/data/a.bin")}}, false)
	if err != nil {
		t.Fatal(err)
	}
	const want = `Duplicate group 1 — 3 copies
  File: "/data/a.bin" [retain]
    Logical: 8 KiB; allocated: 8 KiB
  File: "/data/b.bin"
    Logical: 8 KiB; allocated: 4 KiB
  File: "/data/c.bin"
    Logical: 8 KiB; allocated: 8 KiB
  Potentially recoverable: logical 16 KiB; allocated 12 KiB

Total potentially recoverable: logical 16 KiB; allocated 12 KiB
Allocated estimates may differ from actual freed space.
Scan complete.
`
	var out bytes.Buffer
	if err := writeReport(&out, r, false); err != nil {
		t.Fatal(err)
	}
	if out.String() != want {
		t.Fatalf("got:\n%s\nwant:\n%s", out.String(), want)
	}
	if r.logical != 16384 || r.allocated != 12288 {
		t.Fatalf("accounting changed: %+v", r)
	}
}

func TestReportModesAliasesSparseAndIncomplete(t *testing.T) {
	for _, size := range []uint64{0, 1, 1048576} {
		for _, incomplete := range []bool{false, true} {
			r, err := buildReport([][]*fileRecord{{reportFile(size, 4096, 2, "/z", "/a"), reportFile(size, 0, 1, "/b"), reportFile(size, 8192, 2, "/c")}}, incomplete)
			if err != nil {
				t.Fatal(err)
			}
			for _, byteMode := range []bool{false, true} {
				logical := map[uint64]string{0: "0 B", 1: "1 B", 1048576: "1 MiB"}[size]
				zero, allocatedA, allocatedC := "0 B", "4 KiB", "8 KiB"
				if byteMode {
					logical, zero, allocatedA, allocatedC = fmt.Sprintf("%d bytes", size), "0 bytes", "4096 bytes", "8192 bytes"
				}
				ending := "Scan complete.\n"
				if incomplete {
					ending = "Scan incomplete; results cover successfully validated files only.\n"
				}
				want := fmt.Sprintf("Duplicate group 1 — 3 copies\n  File: \"/a\" [retain]\n    Logical: %s; allocated: %s\n    Hard link: \"/z\"\n  File: \"/b\"\n    Logical: %s; allocated: %s\n  File: \"/c\" [external or unobserved hard links; excluded from estimates]\n    Logical: %s; allocated: %s\n  Potentially recoverable: logical %s; allocated %s\n\nTotal potentially recoverable: logical %s; allocated %s\n%s%s", logical, allocatedA, logical, zero, logical, allocatedC, logical, zero, logical, zero, reportCaveat, ending)
				var out bytes.Buffer
				if err := writeReport(&out, r, byteMode); err != nil {
					t.Fatal(err)
				}
				if out.String() != want {
					t.Fatalf("size=%d bytes=%v incomplete=%v\ngot:\n%s\nwant:\n%s", size, byteMode, incomplete, out.String(), want)
				}
				if r.logical != size || r.allocated != 0 {
					t.Fatalf("accounting changed: %+v", r)
				}
			}
		}
	}
}

func TestReportRoundsExactTotals(t *testing.T) {
	for _, separateGroups := range []bool{false, true} {
		groups := [][]*fileRecord{{reportFile(1530, 1530, 1, "/a"), reportFile(1530, 1530, 1, "/b"), reportFile(1530, 1530, 1, "/c")}}
		if separateGroups {
			groups = [][]*fileRecord{{reportFile(1530, 1530, 1, "/a"), reportFile(1530, 1530, 1, "/b")}, {reportFile(1530, 1530, 1, "/c"), reportFile(1530, 1530, 1, "/d")}}
		}
		r, err := buildReport(groups, false)
		if err != nil {
			t.Fatal(err)
		}
		if r.logical != 3060 || r.allocated != 3060 {
			t.Fatalf("incorrect exact totals: %+v", r)
		}
		for _, byteMode := range []bool{false, true} {
			var out bytes.Buffer
			if err := writeReport(&out, r, byteMode); err != nil {
				t.Fatal(err)
			}
			file, total := "1.49 KiB", "2.99 KiB"
			if byteMode {
				file, total = "1530 bytes", "3060 bytes"
			}
			if !strings.Contains(out.String(), "Logical: "+file+"; allocated: "+file) || !strings.Contains(out.String(), "Total potentially recoverable: logical "+total+"; allocated "+total) {
				t.Fatal(out.String())
			}
			group := total
			if separateGroups {
				group = file
			}
			if strings.Count(out.String(), "  Potentially recoverable: logical "+group+"; allocated "+group) != len(groups) {
				t.Fatal(out.String())
			}
		}
	}
}

// TestRunPresentationModes verifies option aliases, default units, and every
// real report size field; the reference formatter uses test-only rational math.
func TestRunPresentationModes(t *testing.T) {
	base := t.TempDir()
	for _, name := range []string{"a", "b"} {
		if err := os.WriteFile(filepath.Join(base, name), bytes.Repeat([]byte("x"), 1530), 0600); err != nil {
			t.Fatal(err)
		}
	}
	root := mustRoot(t, base)
	metadata, err := metadataAt(root, "b")
	if err != nil {
		t.Fatal(err)
	}
	for _, prefix := range [][]string{nil, {"-b"}, {"--bytes"}, {"-b", "--bytes", "-b"}, {"--bytes", "--"}} {
		args := append(append([]string{}, prefix...), base)
		var out, diagnostic bytes.Buffer
		if status := run(args, &out, &diagnostic); status != 0 || diagnostic.Len() != 0 {
			t.Fatalf("%q: %d %q", args, status, diagnostic.String())
		}
		logical, allocated := "1.49 KiB", rationalSize(metadata.allocated)
		if len(prefix) > 0 {
			logical, allocated = "1530 bytes", fmt.Sprintf("%d bytes", metadata.allocated)
		}
		if strings.Count(out.String(), "Logical: "+logical+"; allocated: "+allocated) != 2 || strings.Count(out.String(), "recoverable: logical "+logical+"; allocated "+allocated) != 2 {
			t.Fatal(out.String())
		}
	}
}
