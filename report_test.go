package main

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"math/rand"
	"reflect"
	"strings"
	"testing"
)

// reportFile uses synthetic metadata to test exact allocation and overflow values
// independently of the test filesystem's allocation policy.
func reportFile(size, allocated, links uint64, paths ...string) *fileRecord {
	f := &fileRecord{metadata: fileMetadata{logical: size, allocated: allocated, links: links}}
	for _, path := range paths {
		f.aliases = append(f.aliases, fileAlias{absolute: path})
	}
	return f
}

const reportCaveat = "Allocated estimates may differ from actual freed space.\n"

func TestReportExample(t *testing.T) {
	groups := [][]*fileRecord{{reportFile(8192, 8192, 1, "/data/c.bin"), reportFile(8192, 4096, 1, "/data/b.bin"), reportFile(8192, 8192, 1, "/data/a.bin")}}
	r, err := buildReport(groups, false)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := writeReport(&out, r, true); err != nil {
		t.Fatal(err)
	}
	want := `Duplicate group 1 — 3 copies
  File: "/data/a.bin" [retain]
    Logical: 8192 bytes; allocated: 8192 bytes
  File: "/data/b.bin"
    Logical: 8192 bytes; allocated: 4096 bytes
  File: "/data/c.bin"
    Logical: 8192 bytes; allocated: 8192 bytes
  Potentially recoverable: logical 16384 bytes; allocated 12288 bytes

Total potentially recoverable: logical 16384 bytes; allocated 12288 bytes
Allocated estimates may differ from actual freed space.
Scan complete.
`
	if out.String() != want {
		t.Fatalf("got:\n%s\nwant:\n%s", out.String(), want)
	}
	if groups[0][0].aliases[0].absolute != "/data/c.bin" {
		t.Fatal("mutated input")
	}
}

func TestReportAliasesExternalAndEmpty(t *testing.T) {
	groups := [][]*fileRecord{{reportFile(0, 0, 2, "/z", "/a"), reportFile(0, 0, 1, "/b"), reportFile(0, 0, 2, "/c")}}
	r, err := buildReport(groups, true)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := writeReport(&out, r, true); err != nil {
		t.Fatal(err)
	}
	want := `Duplicate group 1 — 3 copies
  File: "/a" [retain]
    Logical: 0 bytes; allocated: 0 bytes
    Hard link: "/z"
  File: "/b"
    Logical: 0 bytes; allocated: 0 bytes
  File: "/c" [external or unobserved hard links; excluded from estimates]
    Logical: 0 bytes; allocated: 0 bytes
  Potentially recoverable: logical 0 bytes; allocated 0 bytes

Total potentially recoverable: logical 0 bytes; allocated 0 bytes
Allocated estimates may differ from actual freed space.
Scan incomplete; results cover successfully validated files only.
`
	if out.String() != want {
		t.Fatalf("got:\n%s", out.String())
	}
	if groups[0][0].aliases[0].absolute != "/z" {
		t.Fatal("mutated aliases")
	}
	// Both retained and redundant external-link files need labels; neither adds savings.
	groups = [][]*fileRecord{{reportFile(7, 512, 2, "/a"), reportFile(7, 1024, 2, "/b"), reportFile(7, 2048, 1, "/c")}}
	r, err = buildReport(groups, false)
	if err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := writeReport(&out, r, true); err != nil {
		t.Fatal(err)
	}
	if r.logical != 7 || r.allocated != 2048 || strings.Count(out.String(), "[external or unobserved hard links; excluded from estimates]") != 2 || !strings.Contains(out.String(), `File: "/a" [retain] [external`) {
		t.Fatal(out.String())
	}
}

func TestReportEmptyAndExcluded(t *testing.T) {
	for _, byteMode := range []bool{false, true} {
		t.Run(fmt.Sprintf("bytes=%v", byteMode), func(t *testing.T) {

			f := reportFile(1, 1, 1, "/b")
			f.excluded = true
			for _, groups := range [][][]*fileRecord{nil, {{reportFile(1, 1, 1, "/a"), f}}} {
				for _, incomplete := range []bool{false, true} {
					r, err := buildReport(groups, incomplete)
					if err != nil {
						t.Fatal(err)
					}
					var out bytes.Buffer
					if err := writeReport(&out, r, byteMode); err != nil {
						t.Fatal(err)
					}
					ending := "Scan complete.\n"
					if incomplete {
						ending = "Scan incomplete; results cover successfully validated files only.\n"
					}
					want := "No duplicate files found.\nTotal potentially recoverable: logical 0 bytes; allocated 0 bytes\n" + reportCaveat + ending
					if !byteMode {
						want = strings.ReplaceAll(want, "0 bytes", "0 B")
					}
					if out.String() != want {
						t.Fatalf("%q", out.String())
					}
				}
			}

		})
	}
}

func TestReportOrderingAndQuotedPaths(t *testing.T) {
	for _, byteMode := range []bool{false, true} {
		t.Run(fmt.Sprintf("bytes=%v", byteMode), func(t *testing.T) {

			groups := [][]*fileRecord{
				{reportFile(1, 0, 2, "/z", "/a\n\"\\\xff"), reportFile(1, 0, 1, "/b")},
				{reportFile(2, 512, 1, "/d"), reportFile(2, 1024, 1, "/c")},
			}
			random := rand.New(rand.NewSource(42))
			var baseline string
			for iteration := 0; iteration < 30; iteration++ {
				random.Shuffle(len(groups), func(i, j int) { groups[i], groups[j] = groups[j], groups[i] })
				for _, g := range groups {
					random.Shuffle(len(g), func(i, j int) { g[i], g[j] = g[j], g[i] })
					for _, f := range g {
						random.Shuffle(len(f.aliases), func(i, j int) { f.aliases[i], f.aliases[j] = f.aliases[j], f.aliases[i] })
					}
				}
				r, err := buildReport(groups, false)
				if err != nil {
					t.Fatal(err)
				}
				var out bytes.Buffer
				if err := writeReport(&out, r, byteMode); err != nil {
					t.Fatal(err)
				}
				if iteration == 0 {
					baseline = out.String()
				} else if out.String() != baseline {
					t.Fatal("nondeterministic report")
				}
			}
			if !strings.Contains(baseline, `File: "/a\n\"\\\xff" [retain]`) || !strings.Contains(baseline, "Duplicate group 2 — 2 copies") {
				t.Fatal(baseline)
			}

		})
	}
}

func TestReportOverflow(t *testing.T) {
	for _, allocated := range []bool{false, true} {
		for _, overall := range []bool{false, true} {
			t.Run(fmt.Sprintf("allocated=%v/overall=%v", allocated, overall), func(t *testing.T) {
				huge := reportFile(math.MaxUint64, 0, 1, "/b")
				one := reportFile(1, 0, 1, "/c")
				if allocated {
					huge.metadata.logical = 0
					huge.metadata.allocated = math.MaxUint64
					one.metadata.logical = 0
					one.metadata.allocated = 1
				}
				groups := [][]*fileRecord{{reportFile(0, 0, 1, "/a"), huge, one}}
				if overall {
					groups = [][]*fileRecord{{reportFile(0, 0, 1, "/a"), huge}, {reportFile(0, 0, 1, "/0"), one}}
				}
				r, err := buildReport(groups, false)
				if err == nil || !strings.Contains(err.Error(), "overflow") || !reflect.DeepEqual(r, report{}) {
					t.Fatalf("report=%+v err=%v", r, err)
				}
			})
		}
	}
	// An external hard link must not enter arithmetic, even at overflow boundaries.
	r, err := buildReport([][]*fileRecord{{reportFile(1, 0, 1, "/a"), reportFile(math.MaxUint64, math.MaxUint64, 2, "/b"), reportFile(1, 1, 1, "/c")}}, false)
	if err != nil || r.logical != 1 || r.allocated != 1 {
		t.Fatalf("%+v %v", r, err)
	}
}

type shortWriter struct{}

func (shortWriter) Write(p []byte) (int, error) { return len(p) / 2, nil }

func TestReportWriteFailures(t *testing.T) {
	for _, byteMode := range []bool{false, true} {
		t.Run(fmt.Sprintf("bytes=%v", byteMode), func(t *testing.T) {

			for _, w := range []io.Writer{failingWriter{}, shortWriter{}} {
				if err := writeReport(w, report{}, byteMode); err == nil {
					t.Fatal("lost output failure")
				}
				// Force a write before final Flush as well as an empty-report flush failure.
				r, err := buildReport([][]*fileRecord{{reportFile(1, 0, 1, "/"+strings.Repeat("a", 8192)), reportFile(1, 0, 1, "/b")}}, false)
				if err != nil {
					t.Fatal(err)
				}
				if err := writeReport(w, r, byteMode); err == nil {
					t.Fatal("lost mid-report failure")
				}
			}

		})
	}
}
