package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// runExecutable tests real process exits and keeps hangs bounded. Application
// code never launches helpers; subprocesses are confined to acceptance tests.
func runExecutable(t *testing.T, binary string, args ...string) (int, string, string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, args...)
	var out, diagnostic bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &diagnostic
	err := cmd.Run()
	if ctx.Err() != nil {
		t.Fatalf("executable timed out: %v", ctx.Err())
	}
	if err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			t.Fatal(err)
		}
		return exit.ExitCode(), out.String(), diagnostic.String()
	}
	return 0, out.String(), diagnostic.String()
}

// fixtureState includes content, location, mode, identity, link count, allocation
// and mutation times. Atime is deliberately excluded: ordinary reads may update it.
type fixtureState struct {
	mode     fs.FileMode
	metadata fileMetadata
	digest   [32]byte
	target   string
}

func snapshotFixture(t *testing.T, base string) map[string]fixtureState {
	t.Helper()
	states := make(map[string]fixtureState)
	err := filepath.WalkDir(base, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		metadata, err := metadataFromStat(info.Sys().(*syscall.Stat_t))
		if err != nil {
			return err
		}
		state := fixtureState{mode: info.Mode(), metadata: metadata}
		if info.Mode().IsRegular() {
			f, err := os.Open(path)
			if err != nil {
				return err
			}
			hash := sha256.New()
			_, readErr := io.Copy(hash, f)
			closeErr := f.Close()
			if err := errors.Join(readErr, closeErr); err != nil {
				return err
			}
			copy(state.digest[:], hash.Sum(nil))
		} else if info.Mode()&os.ModeSymlink != 0 {
			state.target, err = os.Readlink(path)
			if err != nil {
				return err
			}
		}
		relative, err := filepath.Rel(base, path)
		if err != nil {
			return err
		}
		states[relative] = state
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return states
}

func TestExecutableAcceptance(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "dupfind")
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	build := exec.CommandContext(ctx, "go", "build", "-o", binary, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	t.Run("exit-codes-and-streams", func(t *testing.T) {
		base := t.TempDir()
		file := filepath.Join(base, "file")
		writeFixture(t, file)
		link := filepath.Join(base, "link")
		if err := os.Symlink(base, link); err != nil {
			t.Fatal(err)
		}
		for _, tc := range []struct {
			args   []string
			status int
			usage  bool
		}{
			{[]string{"-h"}, 0, true}, {[]string{"--help"}, 0, true}, {nil, 2, true}, {[]string{"--bad"}, 2, true},
			{[]string{base, base}, 2, true}, {[]string{filepath.Join(base, "missing")}, 2, false}, {[]string{file}, 2, false},
			{[]string{link}, 2, false}, {[]string{link + "/.."}, 2, false}, {[]string{base}, 0, false},
		} {
			status, out, diagnostic := runExecutable(t, binary, tc.args...)
			if status != tc.status {
				t.Fatalf("%q: status=%d stderr=%q", tc.args, status, diagnostic)
			}
			if status == 0 {
				if diagnostic != "" || out == "" {
					t.Fatalf("%q %q", out, diagnostic)
				}
			} else if out != "" || diagnostic == "" {
				t.Fatalf("%q %q", out, diagnostic)
			}
			if strings.Contains(out+diagnostic, "Usage:") != tc.usage {
				t.Fatalf("usage mismatch: %q %q", out, diagnostic)
			}
		}
	})
	t.Run("presentation-modes", func(t *testing.T) {
		base := t.TempDir()
		for _, name := range []string{"a", "b"} {
			if err := os.WriteFile(filepath.Join(base, name), []byte("x"), 0600); err != nil {
				t.Fatal(err)
			}
		}
		metadata, err := metadataAt(mustRoot(t, base), "b")
		if err != nil {
			t.Fatal(err)
		}
		for _, prefix := range [][]string{nil, {"-b"}, {"--bytes"}, {"-b", "--bytes", "--"}} {
			args := append(append([]string{}, prefix...), base)
			status, out, diagnostic := runExecutable(t, binary, args...)
			logical, allocated := "1 B", rationalSize(metadata.allocated)
			if len(prefix) > 0 {
				logical, allocated = "1 bytes", fmt.Sprintf("%d bytes", metadata.allocated)
			}
			if status != 0 || diagnostic != "" || strings.Count(out, "Logical: "+logical+"; allocated: "+allocated) != 2 || strings.Count(out, "recoverable: logical "+logical+"; allocated "+allocated) != 2 {
				t.Fatalf("%q: status=%d stdout=%q stderr=%q", args, status, out, diagnostic)
			}
		}
	})
	t.Run("read-only-repeatable-special-files", func(t *testing.T) {
		base := t.TempDir()
		if err := os.Mkdir(filepath.Join(base, "nested"), 0700); err != nil {
			t.Fatal(err)
		}
		prefix := bytes.Repeat([]byte("x"), prefixBytes)
		for name, data := range map[string][]byte{"a": []byte("payload"), "nested/b": []byte("payload"), "empty-a": {}, "empty-b": {}, "large-a": append(append([]byte(nil), prefix...), 'a'), "large-b": append(append([]byte(nil), prefix...), 'b'), ".hidden": []byte("unique")} {
			if err := os.WriteFile(filepath.Join(base, name), data, 0640); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.Link(filepath.Join(base, "a"), filepath.Join(base, "z-alias")); err != nil {
			t.Fatal(err)
		}
		for name, target := range map[string]string{"file-symlink": "a", "directory-symlink": "nested", "dangling": "missing", "cycle": "."} {
			if err := os.Symlink(target, filepath.Join(base, name)); err != nil {
				t.Fatal(err)
			}
		}
		if err := syscall.Mkfifo(filepath.Join(base, "fifo"), 0600); err != nil {
			t.Fatal(err)
		}
		listener, err := net.Listen("unix", filepath.Join(base, "socket"))
		if err != nil {
			t.Fatal(err)
		}
		defer listener.Close()
		before := snapshotFixture(t, base)
		var first string
		for i := 0; i < 3; i++ {
			status, out, diagnostic := runExecutable(t, binary, base)
			if status != 0 || diagnostic != "" {
				t.Fatalf("%d %q", status, diagnostic)
			}
			if strings.Count(out, "Duplicate group ") != 2 || strings.Count(out, "— 2 copies") != 2 || !strings.Contains(out, "Hard link:") || strings.Contains(out, "large-") || strings.Contains(out, "symlink") || strings.Contains(out, "fifo") || strings.Contains(out, "socket") {
				t.Fatal(out)
			}
			if i == 0 {
				first = out
			} else if out != first {
				t.Fatal("unchanged fixture report changed")
			}
		}
		if after := snapshotFixture(t, base); !reflect.DeepEqual(before, after) {
			t.Fatal("scan changed fixture content, paths, metadata or link relationships")
		}
	})
	t.Run("permissions", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("requires an unprivileged account")
		}
		base := t.TempDir()
		for _, name := range []string{"a", "b", "locked"} {
			writeFixture(t, filepath.Join(base, name))
		}
		locked := filepath.Join(base, "locked")
		if err := os.Chmod(locked, 0); err != nil {
			t.Fatal(err)
		}
		status, out, diagnostic := runExecutable(t, binary, base)
		if status != 1 || !strings.Contains(out, "— 2 copies") || !strings.Contains(out, "Scan incomplete;") || !strings.Contains(diagnostic, strconv.Quote(locked)) {
			t.Fatalf("%d %q %q", status, out, diagnostic)
		}
		if err := os.Chmod(locked, 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(base, 0); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := os.Chmod(base, 0700); err != nil {
				t.Error(err)
			}
		})
		status, out, diagnostic = runExecutable(t, binary, base)
		if status != 1 || out != "" || !strings.Contains(diagnostic, strconv.Quote(base)) {
			t.Fatalf("%d %q %q", status, out, diagnostic)
		}
	})
	t.Run("external-links", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, "scan")
		if err := os.Mkdir(root, 0700); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"a", "b", "c"} {
			if err := os.WriteFile(filepath.Join(root, name), []byte("same"), 0600); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.Link(filepath.Join(root, "b"), filepath.Join(base, "external")); err != nil {
			t.Fatal(err)
		}
		before := snapshotFixture(t, base)
		status, out, diagnostic := runExecutable(t, binary, "--bytes", root)
		if status != 0 || diagnostic != "" || !strings.Contains(out, "— 3 copies") || strings.Count(out, "[external or unobserved hard links; excluded from estimates]") != 1 || !strings.Contains(out, "Total potentially recoverable: logical 4 bytes;") {
			t.Fatalf("%d %q %q", status, out, diagnostic)
		}
		if !reflect.DeepEqual(before, snapshotFixture(t, base)) {
			t.Fatal("external-link fixture changed")
		}
	})
	t.Run("network-disabled", func(t *testing.T) {
		// New user/network namespaces isolate the child without root privileges or
		// external helpers. Environments that prohibit unprivileged namespaces skip.
		base := t.TempDir()
		writeFixture(t, filepath.Join(base, "a"))
		writeFixture(t, filepath.Join(base, "b"))
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, binary, base)
		cmd.SysProcAttr = &syscall.SysProcAttr{Cloneflags: syscall.CLONE_NEWUSER | syscall.CLONE_NEWNET, UidMappings: []syscall.SysProcIDMap{{ContainerID: 0, HostID: os.Getuid(), Size: 1}}, GidMappings: []syscall.SysProcIDMap{{ContainerID: 0, HostID: os.Getgid(), Size: 1}}, GidMappingsEnableSetgroups: false}
		var out, diagnostic bytes.Buffer
		cmd.Stdout = &out
		cmd.Stderr = &diagnostic
		err := cmd.Run()
		if errors.Is(err, syscall.EPERM) || errors.Is(err, syscall.EINVAL) || errors.Is(err, syscall.ENOSYS) {
			t.Skipf("unprivileged network namespace unavailable: %v", err)
		}
		if err != nil || ctx.Err() != nil || diagnostic.Len() != 0 || !strings.Contains(out.String(), "— 2 copies") {
			t.Fatalf("err=%v timeout=%v out=%q stderr=%q", err, ctx.Err(), out.String(), diagnostic.String())
		}
	})
}

func TestSparseAllocationAcceptance(t *testing.T) {
	base := t.TempDir()
	const size = 1024 * 1024
	sparse, err := os.Create(filepath.Join(base, "b-sparse"))
	if err != nil {
		t.Fatal(err)
	}
	if err := sparse.Truncate(size); err != nil {
		sparse.Close()
		t.Fatal(err)
	}
	if err := sparse.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, "a-dense"), make([]byte, size), 0600); err != nil {
		t.Fatal(err)
	}
	root, absolute, err := openRoot(base)
	if err != nil {
		t.Fatal(err)
	}
	sparseMeta, err := metadataAt(root, "b-sparse")
	if err != nil {
		closeFile(root)
		t.Fatal(err)
	}
	denseMeta, err := metadataAt(root, "a-dense")
	if err != nil {
		closeFile(root)
		t.Fatal(err)
	}
	r, err := collectReport(root, absolute, func(e error) error { t.Error(e); return nil })
	if err != nil || r.incomplete || len(r.groups) != 1 || len(r.groups[0].files) != 2 || r.logical != size || r.allocated != sparseMeta.allocated {
		t.Fatalf("report=%+v err=%v", r, err)
	}
	for _, byteMode := range []bool{false, true} {
		var out bytes.Buffer
		if err := writeReport(&out, r, byteMode); err != nil {
			t.Fatal(err)
		}
		logical, allocated := "1 MiB", rationalSize(sparseMeta.allocated)
		if byteMode {
			logical, allocated = "1048576 bytes", fmt.Sprintf("%d bytes", sparseMeta.allocated)
		}
		if !strings.Contains(out.String(), "Logical: "+logical+"; allocated: "+allocated) || strings.Count(out.String(), "recoverable: logical "+logical+"; allocated "+allocated) != 2 {
			t.Fatal(out.String())
		}
	}
	t.Logf("logical=%d sparse allocation=%d dense allocation=%d", size, sparseMeta.allocated, denseMeta.allocated)
	t.Run("different-allocation", func(t *testing.T) {
		if sparseMeta.allocated == denseMeta.allocated {
			t.Skip("filesystem did not expose differing allocations for sparse and dense files")
		}
	})
	t.Run("zero-allocation", func(t *testing.T) {
		if sparseMeta.allocated != 0 {
			t.Skip("filesystem allocates blocks for a truncated sparse file")
		}
	})
}

func TestReplacementChecksTimeout(t *testing.T) {
	// Run deterministic replacement tests in a child test process: a regression
	// that opens a FIFO without NONBLOCK is terminated instead of hanging the suite.
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	status, out, diagnostic := runExecutable(t, binary, "-test.run=^(TestOpenReplacement|TestReopenParentValidation)$", "-test.v")
	if status != 0 || !strings.Contains(out, "PASS") {
		t.Fatalf("%d %q %q", status, out, diagnostic)
	}
}

func TestMultiDeviceAcceptance(t *testing.T) {
	// No arbitrary filesystem is used as test data. An optional, explicitly
	// designated disposable second root enables cross-device integration coverage.
	second := os.Getenv("DUPFIND_TEST_SECOND_DEVICE_ROOT")
	if second == "" {
		t.Skip("no explicitly designated disposable second-device root; synthetic device/inode coverage remains in TestScanIdentityCollection")
	}
	base := t.TempDir()
	other, err := os.MkdirTemp(second, "dupfind-test-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(other); err != nil {
			t.Error(err)
		}
	})
	for _, dir := range []string{base, other} {
		writeFixture(t, filepath.Join(dir, "copy"))
	}
	var files []*fileRecord
	for _, dir := range []string{base, other} {
		root := mustRoot(t, dir)
		result, err := scanTree(root, dir, func(e error) error { t.Error(e); return nil })
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, result.files...)
	}
	if len(files) != 2 {
		t.Fatalf("expected two discovered files, got %d", len(files))
	}
	if files[0].metadata.id.device == files[1].metadata.id.device {
		t.Skip("designated roots are on the same device")
	}
	s := newScanner(func(e error) error { t.Error(e); return nil })
	for _, f := range files {
		if err := s.recordFile(f.metadata, f.aliases[0]); err != nil {
			t.Fatal(err)
		}
	}
	if len(s.result.files) != 2 {
		t.Fatal("merged distinct device identities")
	}
}

func TestMountBoundaryAcceptance(t *testing.T) {
	// Creating mounts is outside ordinary test authorization. Runtime traversal of
	// mount boundaries needs an externally provisioned disposable mounted fixture.
	t.Skip("no provisioned disposable mount-boundary fixture; traversal has no device-boundary filter")
}

func TestDeviceEntryAcceptance(t *testing.T) {
	t.Skip("no provisioned disposable device fixture; ordinary tests do not create privileged devices")
}
