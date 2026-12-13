package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// mustRoot opens a test-owned root and ensures its descriptor is closed before
// t.TempDir removes the fixtures. All filesystem mutations stay in those fixtures.
func mustRoot(t *testing.T, path string) *os.File {
	t.Helper()
	f, _, err := openRoot(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := closeFile(f); err != nil {
			t.Error(err)
		}
	})
	return f
}

func writeFixture(t *testing.T, path string) {
	t.Helper()
	if err := os.WriteFile(path, []byte("synthetic contents"), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestOpenRoot(t *testing.T) {
	base := t.TempDir()
	if err := os.Mkdir(filepath.Join(base, "dir"), 0700); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, filepath.Join(base, "file"))
	for name, target := range map[string]string{"link": "dir", "dangling": "absent"} {
		if err := os.Symlink(target, filepath.Join(base, name)); err != nil {
			t.Fatal(err)
		}
	}
	// Chdir is restored by testing; no tests in this package run in parallel.
	t.Chdir(base)
	tests := []struct {
		path    string
		invalid bool
	}{
		{base, false}, {".", false}, {"dir", false}, {"dir/", false},
		{"dir/../dir//.", false}, {base + "/dir/..", false},
		{"", true}, {"missing", true}, {"file", true}, {"file/", true},
		{"file/..", true}, {"dir/missing/..", true}, {"link", true},
		{"link/", true}, {"link/..", true}, {"link/../dir", true},
		{"link/.", true}, {"dangling", true}, {base + "/link/..", true},
	}
	for _, tt := range tests {
		t.Run(strconv.Quote(tt.path), func(t *testing.T) {
			f, absolute, err := openRoot(tt.path)
			if tt.invalid {
				if f != nil || absolute != "" || err == nil || !invalidRoot(err) {
					t.Fatalf("openRoot = (%v, %q, %v), want invalid root", f, absolute, err)
				}
				if !strings.Contains(err.Error(), strconv.Quote(tt.path)) {
					t.Errorf("unquoted root: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				if err := closeFile(f); err != nil {
					t.Error(err)
				}
			}()
			want, err := filepath.Abs(tt.path)
			if err != nil {
				t.Fatal(err)
			}
			if absolute != want {
				t.Errorf("absolute = %q, want %q", absolute, want)
			}
			m, err := descriptorMetadata(f)
			if err != nil || m.kind != syscall.S_IFDIR {
				t.Fatalf("root metadata = %+v, %v", m, err)
			}
			// A successful root must be readable, not merely an O_PATH descriptor.
			if _, err := f.ReadDir(-1); err != nil {
				t.Errorf("read root: %v", err)
			}
		})
	}
}

func TestRootPermissions(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("requires an unprivileged account; root bypasses mode restrictions")
	}
	base := t.TempDir()
	locked := filepath.Join(base, "locked")
	if err := os.Mkdir(locked, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chmod(locked, 0700); err != nil {
			t.Error(err)
		}
	})
	f, _, err := openRoot(locked)
	if f != nil {
		closeFile(f)
		t.Fatal("opened inaccessible root")
	}
	if !errors.Is(err, syscall.EACCES) || invalidRoot(err) {
		t.Fatalf("want operational permission failure, got %v", err)
	}
	var out, diagnostic bytes.Buffer
	if status := run([]string{locked}, &out, &diagnostic); status != 1 {
		t.Fatalf("status = %d", status)
	}
	if out.Len() != 0 || !strings.Contains(diagnostic.String(), strconv.Quote(locked)) || strings.Contains(diagnostic.String(), "Usage:") {
		t.Fatalf("unexpected streams: %q, %q", out.String(), diagnostic.String())
	}
	// Search-only intermediate directories must remain usable: traversal needs
	// read permission on the final root, not on all its ancestors.
	if err := os.Chmod(locked, 0700); err != nil {
		t.Fatal(err)
	}
	child := filepath.Join(locked, "child")
	if err := os.Mkdir(child, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(locked, 0100); err != nil {
		t.Fatal(err)
	}
	f, _, err = openRoot(child)
	if err != nil {
		t.Fatal(err)
	}
	if err := closeFile(f); err != nil {
		t.Fatal(err)
	}
}

func TestRunRootValidation(t *testing.T) {
	base := t.TempDir()
	bad := filepath.Join(base, "missing\n\"\\\xff")
	writeFixture(t, filepath.Join(base, "file"))
	if err := os.Symlink(".", filepath.Join(base, "link")); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{bad, "", filepath.Join(base, "file"), base + "/link/.."} {
		var stdout, stderr bytes.Buffer
		if got := run([]string{path}, &stdout, &stderr); got != 2 {
			t.Errorf("run(%q) = %d", path, got)
		}
		if stdout.Len() != 0 || strings.Contains(stderr.String(), "Usage:") || strings.Count(stderr.String(), "\n") != 1 || !strings.Contains(stderr.String(), strconv.Quote(path)) {
			t.Errorf("unexpected streams: stdout=%q stderr=%q", stdout.String(), stderr.String())
		}
		if got := run([]string{path}, &stdout, failingWriter{}); got != 1 {
			t.Errorf("failed diagnostic status = %d", got)
		}
	}
	var stdout, stderr bytes.Buffer
	if status := run([]string{base}, &stdout, &stderr); status != 0 {
		t.Fatalf("status = %d", status)
	}
	if !strings.HasPrefix(stdout.String(), "No duplicate files found.\n") || !strings.HasSuffix(stdout.String(), "Scan complete.\n") || stderr.Len() != 0 {
		t.Fatalf("unexpected streams: %q, %q", stdout.String(), stderr.String())
	}
}

func TestMetadataDecodingAndComparison(t *testing.T) {
	st := syscall.Stat_t{Dev: 1, Ino: 2, Mode: syscall.S_IFREG | 0600, Size: 42, Blocks: 3, Nlink: 2,
		Mtim: syscall.Timespec{Sec: -10, Nsec: 123}, Ctim: syscall.Timespec{Sec: math.MaxInt64, Nsec: 456}}
	want := fileMetadata{id: fileID{1, 2}, kind: syscall.S_IFREG, logical: 42, allocated: 1536, links: 2,
		modified: fileTime{-10, 123}, changed: fileTime{math.MaxInt64, 456}}
	got, err := metadataFromStat(&st)
	if err != nil || got != want {
		t.Fatalf("metadata = %+v, %v; want %+v", got, err, want)
	}
	if err := validateMetadata(got, want); err != nil {
		t.Fatal(err)
	}
	// Vary every required discovery field independently, including device versus
	// inode and both parts of each timestamp.
	mutations := []struct {
		name   string
		change func(*fileMetadata)
	}{
		{"device", func(m *fileMetadata) { m.id.device++ }}, {"inode", func(m *fileMetadata) { m.id.inode++ }},
		{"type", func(m *fileMetadata) { m.kind = syscall.S_IFDIR }}, {"size", func(m *fileMetadata) { m.logical++ }},
		{"allocation", func(m *fileMetadata) { m.allocated++ }}, {"links", func(m *fileMetadata) { m.links++ }},
		{"mtime seconds", func(m *fileMetadata) { m.modified.seconds++ }}, {"mtime nanos", func(m *fileMetadata) { m.modified.nanoseconds++ }},
		{"ctime seconds", func(m *fileMetadata) { m.changed.seconds-- }}, {"ctime nanos", func(m *fileMetadata) { m.changed.nanoseconds++ }},
	}
	for _, tt := range mutations {
		t.Run(tt.name, func(t *testing.T) {
			changed := got
			tt.change(&changed)
			if validateMetadata(changed, got) == nil {
				t.Fatal("missed change")
			}
		})
	}
	st.Atim = syscall.Timespec{Sec: 123, Nsec: 456}
	after, err := metadataFromStat(&st)
	if err != nil || validateMetadata(after, got) != nil {
		t.Fatal("atime must not affect validation")
	}
	for _, mutate := range []func(*syscall.Stat_t){
		func(s *syscall.Stat_t) { s.Size = -1 }, func(s *syscall.Stat_t) { s.Blocks = -1 },
		func(s *syscall.Stat_t) { s.Blocks = math.MaxInt64 }, func(s *syscall.Stat_t) { s.Nlink = 0 },
		func(s *syscall.Stat_t) { s.Mtim.Nsec = -1 }, func(s *syscall.Stat_t) { s.Mtim.Nsec = 1e9 },
		func(s *syscall.Stat_t) { s.Ctim.Nsec = -1 }, func(s *syscall.Stat_t) { s.Ctim.Nsec = 1e9 },
	} {
		bad := st
		mutate(&bad)
		if _, err := metadataFromStat(&bad); err == nil {
			t.Errorf("accepted invalid metadata: %+v", bad)
		}
	}
	if _, err := metadataFromStat(nil); err == nil {
		t.Fatal("accepted missing metadata")
	}
	st.Size = math.MaxInt64
	st.Blocks = int64(uint64(math.MaxUint64) / 512)
	boundary, err := metadataFromStat(&st)
	if err != nil || boundary.logical != math.MaxInt64 || boundary.allocated != uint64(st.Blocks)*512 {
		t.Fatalf("boundary conversion: %+v, %v", boundary, err)
	}
	st.Blocks = 0
	sparse, err := metadataFromStat(&st)
	if err != nil || sparse.allocated != 0 {
		t.Fatalf("zero allocation: %+v, %v", sparse, err)
	}
}

func TestChildMetadataAndRead(t *testing.T) {
	base := t.TempDir()
	writeFixture(t, filepath.Join(base, "file"))
	if err := os.Link(filepath.Join(base, "file"), filepath.Join(base, "alias")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("file", filepath.Join(base, "link")); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(filepath.Join(base, "fifo"), 0600); err != nil {
		t.Fatal(err)
	}
	root := mustRoot(t, base)
	original, err := metadataAt(root, "file")
	if err != nil {
		t.Fatal(err)
	}
	alias, err := metadataAt(root, "alias")
	if err != nil || alias != original || alias.links != 2 {
		t.Fatalf("hard-link metadata: %+v, %v", alias, err)
	}
	for name, kind := range map[string]uint32{"link": syscall.S_IFLNK, "fifo": syscall.S_IFIFO} {
		m, err := metadataAt(root, name)
		if err != nil || m.kind != kind {
			t.Fatalf("metadata %q = %+v, %v", name, m, err)
		}
		if f, err := openRegular(root, name, m); err == nil {
			closeFile(f)
			t.Fatalf("opened special entry %s", name)
		}
	}
	f, err := openRegular(root, "file", original)
	if err != nil {
		t.Fatal(err)
	}
	data, readErr := io.ReadAll(f)
	after, statErr := descriptorMetadata(f)
	closeErr := closeFile(f)
	if err := errors.Join(readErr, statErr, closeErr); err != nil {
		t.Fatal(err)
	}
	if string(data) != "synthetic contents" || validateMetadata(after, original) != nil {
		t.Fatal("read changed file metadata or contents")
	}
	if _, err := metadataAt(root, "missing"); !errors.Is(err, syscall.ENOENT) {
		t.Fatalf("missing: %v", err)
	}
	for _, name := range []string{"", ".", "..", "../file", "/file", "dir/file", "bad\x00name"} {
		if _, err := metadataAt(root, name); err == nil {
			t.Errorf("accepted child %q", name)
		}
		if f, err := openRegular(root, name, original); err == nil {
			closeFile(f)
			t.Errorf("opened child %q", name)
		}
	}
}

// TestOpenReplacement uses a subprocess deadline so a regression that opens a
// replacement FIFO in blocking mode fails promptly rather than hanging the suite.
// Replacements happen exactly after discovery, with no scheduler/timing races.
func TestOpenReplacement(t *testing.T) {
	if os.Getenv("DUPFIND_REPLACEMENT_CHILD") != "1" {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestOpenReplacement$", "-test.v")
		cmd.Env = append(os.Environ(), "DUPFIND_REPLACEMENT_CHILD=1")
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("replacement subprocess: %v (%v)\n%s", err, ctx.Err(), output)
		}
		return
	}
	for _, replacement := range []string{"symlink", "fifo", "directory", "regular", "missing"} {
		t.Run(replacement, func(t *testing.T) {
			base := t.TempDir()
			path := filepath.Join(base, "file")
			writeFixture(t, path)
			root := mustRoot(t, base)
			expected, err := metadataAt(root, "file")
			if err != nil {
				t.Fatal(err)
			}
			// Keep the original inode alive so the regular replacement cannot reuse it.
			if err := os.Rename(path, filepath.Join(base, "original")); err != nil {
				t.Fatal(err)
			}
			switch replacement {
			case "symlink":
				err = os.Symlink("original", path)
			case "fifo":
				err = syscall.Mkfifo(path, 0600)
			case "directory":
				err = os.Mkdir(path, 0700)
			case "regular":
				writeFixture(t, path)
			}
			if err != nil {
				t.Fatal(err)
			}
			f, err := openVerifiedRegular(root, "file", expected)
			if err == nil || f != nil {
				if f != nil {
					closeFile(f)
				}
				t.Fatalf("accepted %s replacement", replacement)
			}
		})
	}
}

func TestReopenParentValidation(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, "dir")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, filepath.Join(dir, "file"))
	root := mustRoot(t, base)
	dm, err := metadataAt(root, "dir")
	if err != nil {
		t.Fatal(err)
	}
	child, err := openDirectory(root, "dir", dm.id)
	if err != nil {
		t.Fatal(err)
	}
	expected, err := metadataAt(child, "file")
	if err != nil {
		t.Fatal(err)
	}
	if err := closeFile(child); err != nil {
		t.Fatal(err)
	}
	parents := []directoryRef{{"dir", dm.id}}
	f, err := reopenRegular(root, parents, "file", expected)
	if err != nil {
		t.Fatal(err)
	}
	if err := closeFile(f); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(dir, filepath.Join(base, "old")); err != nil {
		t.Fatal(err)
	}
	for _, replacement := range []string{"symlink", "fifo", "directory"} {
		switch replacement {
		case "symlink":
			err = os.Symlink("old", dir)
		case "fifo":
			err = syscall.Mkfifo(dir, 0600)
		case "directory":
			err = os.Mkdir(dir, 0700)
		}
		if err != nil {
			t.Fatal(err)
		}
		if f, err := reopenRegular(root, parents, "file", expected); err == nil {
			closeFile(f)
			t.Errorf("accepted parent %s", replacement)
		}
		if f, err := openDirectory(root, "dir", dm.id); err == nil {
			closeFile(f)
			t.Errorf("opened parent %s", replacement)
		}
		if err := os.Remove(dir); err != nil {
			t.Fatal(err)
		}
	}
	if f, err := reopenRegular(root, parents, "file", expected); err == nil {
		closeFile(f)
		t.Fatal("accepted missing parent")
	}
	// The borrowed root remains open after every successful or failed operation.
	if _, err := descriptorMetadata(root); err != nil {
		t.Fatal(err)
	}
}

func TestSafeErrorAndRootClassification(t *testing.T) {
	path := "odd\n\"\\\xff"
	err := &accessError{"inspect", path, &os.PathError{Op: "stat", Path: path, Err: syscall.EACCES}}
	if strings.ContainsAny(err.Error(), "\n\xff") || strings.Count(err.Error(), strconv.Quote(path)) != 2 || !errors.Is(err, syscall.EACCES) {
		t.Fatalf("unsafe error: %q", err.Error())
	}
	for _, errno := range []syscall.Errno{syscall.ENOENT, syscall.ENOTDIR, syscall.ELOOP, syscall.EACCES, syscall.EMFILE, syscall.EIO} {
		want := errno == syscall.ENOENT || errno == syscall.ENOTDIR || errno == syscall.ELOOP
		if invalidRoot(&accessError{"open", path, errno}) != want {
			t.Errorf("classification for %v", errno)
		}
	}
}

func TestChangedAndUnreadableFile(t *testing.T) {
	base := t.TempDir()
	path := filepath.Join(base, "file")
	writeFixture(t, path)
	root := mustRoot(t, base)
	expected, err := metadataAt(root, "file")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	if f, err := openRegular(root, "file", expected); err == nil {
		closeFile(f)
		t.Fatal("accepted changed contents/size")
	}
	if os.Geteuid() == 0 {
		t.Skip("unreadable file check requires an unprivileged account")
	}
	if err := os.Chmod(path, 0); err != nil {
		t.Fatal(err)
	}
	// O_PATH can inspect an unreadable file; content access must still fail.
	expected, err = metadataAt(root, "file")
	if err != nil {
		t.Fatal(err)
	}
	f, err := openRegular(root, "file", expected)
	if f != nil {
		closeFile(f)
		t.Fatal("opened unreadable file")
	}
	if !errors.Is(err, syscall.EACCES) {
		t.Fatalf("want EACCES, got %v", err)
	}
}

func TestReopenNestedParents(t *testing.T) {
	base := t.TempDir()
	if err := os.MkdirAll(filepath.Join(base, "a", "b"), 0700); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, filepath.Join(base, "a", "b", "file"))
	root := mustRoot(t, base)
	parent := root
	var parents []directoryRef
	for _, name := range []string{"a", "b"} {
		m, err := metadataAt(parent, name)
		if err != nil {
			t.Fatal(err)
		}
		parents = append(parents, directoryRef{name, m.id})
		next, err := openDirectory(parent, name, m.id)
		if err != nil {
			t.Fatal(err)
		}
		if parent != root {
			if err := closeFile(parent); err != nil {
				t.Fatal(err)
			}
		}
		parent = next
	}
	expected, err := metadataAt(parent, "file")
	if err != nil {
		t.Fatal(err)
	}
	if err := closeFile(parent); err != nil {
		t.Fatal(err)
	}
	f, err := reopenRegular(root, parents, "file", expected)
	if err != nil {
		t.Fatal(err)
	}
	if err := closeFile(f); err != nil {
		t.Fatal(err)
	}
	// Reject an identity mismatch even if the spelling still names a directory.
	parents[1].id.inode++
	if f, err := reopenRegular(root, parents, "file", expected); err == nil {
		closeFile(f)
		t.Fatal("accepted mismatched nested parent identity")
	}
	for _, name := range []string{"..", "a/b", "/a"} {
		if f, err := reopenRegular(root, []directoryRef{{name, parents[0].id}}, "file", expected); err == nil {
			closeFile(f)
			t.Errorf("accepted unsafe parent %q", name)
		}
	}
}

// TestDescriptorLifetimes observes only this test process's descriptor table.
// Procfs is optional; the fixture itself and every mutation remain in t.TempDir.
func TestDescriptorLifetimes(t *testing.T) {
	countDescriptors := func() int {
		entries, err := os.ReadDir("/proc/self/fd")
		if err != nil {
			t.Skipf("descriptor-lifetime check requires procfs: %v", err)
		}
		return len(entries)
	}
	base := t.TempDir()
	if err := os.Mkdir(filepath.Join(base, "dir"), 0700); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, filepath.Join(base, "dir", "file"))
	root := mustRoot(t, base)
	dm, err := metadataAt(root, "dir")
	if err != nil {
		t.Fatal(err)
	}
	child, err := openDirectory(root, "dir", dm.id)
	if err != nil {
		t.Fatal(err)
	}
	expected, err := metadataAt(child, "file")
	if err != nil {
		t.Fatal(err)
	}
	if err := closeFile(child); err != nil {
		t.Fatal(err)
	}
	parents := []directoryRef{{"dir", dm.id}}
	before := countDescriptors()
	for i := 0; i < 20; i++ {
		f, _, err := openRoot(base + "/dir/../dir")
		if err != nil {
			t.Fatal(err)
		}
		if err := closeFile(f); err != nil {
			t.Fatal(err)
		}
		if f, _, err := openRoot(base + "/dir/missing"); err == nil {
			closeFile(f)
			t.Fatal("opened missing root")
		}
		f, err = reopenRegular(root, parents, "file", expected)
		if err != nil {
			t.Fatal(err)
		}
		if err := closeFile(f); err != nil {
			t.Fatal(err)
		}
		changed := expected
		changed.logical++
		// Exercise cleanup after an actual content descriptor has been opened.
		child, err := openDirectory(root, "dir", dm.id)
		if err != nil {
			t.Fatal(err)
		}
		if f, err := openVerifiedRegular(child, "file", changed); err == nil {
			closeFile(f)
			t.Fatal("accepted wrong metadata")
		}
		if err := closeFile(child); err != nil {
			t.Fatal(err)
		}
		if f, err := reopenRegular(root, parents, "missing", expected); err == nil {
			closeFile(f)
			t.Fatal("opened missing candidate")
		}
	}
	if after := countDescriptors(); after != before {
		t.Errorf("descriptor count grew from %d to %d", before, after)
	}
}
