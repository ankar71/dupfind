package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestScanTree(t *testing.T) {
	base := t.TempDir()
	if err := os.Mkdir(filepath.Join(base, ".nested"), 0700); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 260; i++ {
		writeFixture(t, filepath.Join(base, fmt.Sprint(i)))
	}
	original := filepath.Join(base, ".nested", "odd\n\xff")
	writeFixture(t, original)
	if err := os.Link(original, filepath.Join(base, "alias")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(".", filepath.Join(base, "cycle")); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(filepath.Join(base, "fifo"), 0600); err != nil {
		t.Fatal(err)
	}
	root := mustRoot(t, base)
	result, err := scanTree(root, base, func(e error) error { t.Error(e); return nil })
	if err != nil || result.incomplete || len(result.files) != 261 {
		t.Fatalf("result: %d %v %v", len(result.files), result.incomplete, err)
	}
	aliases := 0
	for _, r := range result.files {
		for _, a := range r.aliases {
			aliases++
			f, e := reopenRegular(root, a.parents, a.name, r.metadata)
			if e != nil {
				t.Fatal(e)
			}
			if e = closeFile(f); e != nil {
				t.Fatal(e)
			}
		}
	}
	if aliases != 262 {
		t.Fatal(aliases)
	}
}

func TestScanIdentityCollection(t *testing.T) {
	s := newScanner(func(error) error { return nil })
	m := fileMetadata{id: fileID{1, 2}, kind: syscall.S_IFREG, links: 2}
	a := fileAlias{absolute: "/a", name: "a"}
	if err := s.recordFile(m, a); err != nil {
		t.Fatal(err)
	}
	s.recordFile(m, a)
	if len(s.result.files[0].aliases) != 1 {
		t.Fatal("duplicate alias")
	}
	other := m
	other.id.device++
	s.recordFile(other, fileAlias{absolute: "/b", name: "b"})
	if len(s.result.files) != 2 {
		t.Fatal("merged devices")
	}
	m.logical++
	s.recordFile(m, fileAlias{absolute: "/c", name: "c"})
	if !s.result.incomplete || !s.result.files[0].excluded {
		t.Fatal("accepted conflict")
	}
}

func TestScanPartialReadAndFailure(t *testing.T) {
	for _, fatal := range []bool{false, true} {
		t.Run(fmt.Sprint(fatal), func(t *testing.T) {
			base := t.TempDir()
			writeFixture(t, filepath.Join(base, "ok"))
			root := mustRoot(t, base)
			sentinel := errors.New("diagnostic failed")
			s := newScanner(func(error) error {
				if fatal {
					return sentinel
				}
				return nil
			})
			s.names = func(*os.File, int) ([]string, error) { return []string{"missing", "ok"}, syscall.EIO }
			err := s.walkDirectory(root, base, nil, false)
			if !s.result.incomplete {
				t.Fatal("missing incomplete")
			}
			if fatal {
				if !errors.Is(err, sentinel) {
					t.Fatal(err)
				}
			} else if err != nil || len(s.result.files) != 1 {
				t.Fatalf("%v %+v", err, s.result)
			}
			if _, err := descriptorMetadata(root); err != nil {
				t.Fatal("closed borrowed root")
			}
		})
	}
}

func TestScanEOFAndOwnedCleanup(t *testing.T) {
	base := t.TempDir()
	writeFixture(t, filepath.Join(base, "file"))
	root, _, err := openRoot(base)
	if err != nil {
		t.Fatal(err)
	}
	s := newScanner(func(error) error { return nil })
	s.names = func(*os.File, int) ([]string, error) { return []string{"file"}, io.EOF }
	closed := 0
	s.close = func(f *os.File) error { closed++; return closeFile(f) }
	if err = s.walkDirectory(root, base, nil, true); err != nil {
		t.Fatal(err)
	}
	if closed != 1 || len(s.result.files) != 1 || s.result.incomplete {
		t.Fatal("EOF processing or cleanup failed")
	}
}
