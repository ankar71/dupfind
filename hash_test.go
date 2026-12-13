package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

// TestHashReadDiagnosticEscaping exercises the real deferred cleanup join.
// Closing early deterministically makes cleanup fail without leaking a descriptor.
func TestHashReadDiagnosticEscaping(t *testing.T) {
	for _, cleanupFailure := range []bool{false, true} {
		t.Run(fmt.Sprintf("cleanup_failure=%v", cleanupFailure), func(t *testing.T) {
			name := "odd\n\t\r\"\\\xff"
			root, result, base := hashFixture(t, map[string][]byte{name: []byte("same"), "peer": []byte("same")})
			var diagnostics []error
			h := newCandidateHasher(root, &result, func(err error) error {
				diagnostics = append(diagnostics, err)
				return nil
			})
			h.read = func(f *os.File, p []byte) (int, error) {
				if f.Name() != name {
					return f.Read(p)
				}
				if cleanupFailure {
					if err := f.Close(); err != nil {
						t.Fatal(err)
					}
				}
				return 0, &os.PathError{Op: "read", Path: name, Err: syscall.EIO}
			}
			if err := h.hashCandidates(); err != nil {
				t.Fatal(err)
			}
			if len(diagnostics) != 1 || !result.incomplete {
				t.Fatalf("diagnostics=%v incomplete=%v", diagnostics, result.incomplete)
			}
			err := diagnostics[0]
			got := err.Error()
			if strings.ContainsAny(got, "\n\r\t") || !strings.Contains(got, "read "+strconv.Quote(name)+": "+syscall.EIO.Error()) || !strings.Contains(got, strconv.Quote(filepath.Join(base, name))) {
				t.Errorf("unsafe or incomplete read diagnostic: %q", got)
			}
			if !errors.Is(err, syscall.EIO) {
				t.Error("lost read error identity")
			}
			if cleanupFailure {
				if !errors.Is(err, os.ErrClosed) || !strings.Contains(got, "close "+strconv.Quote(name)) || !strings.Contains(got, os.ErrClosed.Error()) {
					t.Errorf("lost cleanup error: %q", got)
				}
			}
		})
	}
}

// hashFixture discovers only synthetic files within an owned temporary tree.
func hashFixture(t *testing.T, contents map[string][]byte) (*os.File, scanResult, string) {
	t.Helper()
	base := t.TempDir()
	for name, data := range contents {
		path := filepath.Join(base, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	root := mustRoot(t, base)
	result, err := scanTree(root, base, func(e error) error { t.Error(e); return nil })
	if err != nil {
		t.Fatal(err)
	}
	return root, result, base
}

func TestHashBoundaries(t *testing.T) {
	for _, size := range []int{0, 16383, 16384, 16385} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			data := bytes.Repeat([]byte("x"), size)
			root, result, _ := hashFixture(t, map[string][]byte{"a": data, "nested/b": data, "singleton": make([]byte, size+1)})
			h := newCandidateHasher(root, &result, func(e error) error { t.Error(e); return nil })
			counts := make(map[string]int)
			h.read = func(f *os.File, p []byte) (int, error) { n, e := f.Read(p); counts[f.Name()] += n; return n, e }
			if err := h.hashCandidates(); err != nil {
				t.Fatal(err)
			}
			groups, err := validateCandidates(root, &result, h.diagnose)
			if err != nil || len(groups) != 1 || len(groups[0]) != 2 || result.incomplete {
				t.Fatalf("groups=%v err=%v incomplete=%v", groups, err, result.incomplete)
			}
			want := size
			if size > prefixBytes {
				want += prefixBytes
			}
			if counts["a"] != want || counts["b"] != want || counts["singleton"] != 0 {
				t.Fatal(counts)
			}
			for _, f := range groups[0] {
				if f.full != sha256.Sum256(data) {
					t.Fatal("incorrect full digest")
				}
			}
		})
	}
}

func TestHashFiltering(t *testing.T) {
	a := bytes.Repeat([]byte("a"), prefixBytes+1)
	b := append([]byte(nil), a...)
	b[len(b)-1] = 'b'
	c := bytes.Repeat([]byte("c"), len(a))
	root, result, _ := hashFixture(t, map[string][]byte{"a": a, "b": b, "c": c, "d": []byte("12"), "e": []byte("34")})
	h := newCandidateHasher(root, &result, func(e error) error { t.Error(e); return nil })
	counts := make(map[string]int)
	h.read = func(f *os.File, p []byte) (int, error) { n, e := f.Read(p); counts[f.Name()] += n; return n, e }
	if err := h.hashCandidates(); err != nil {
		t.Fatal(err)
	}
	if len(hashGroups(result.files, true)) != 0 {
		t.Fatal("unequal contents grouped")
	}
	if counts["a"] != prefixBytes+len(a) || counts["b"] != prefixBytes+len(b) || counts["c"] != prefixBytes || counts["d"] != 2 || counts["e"] != 2 {
		t.Fatal(counts)
	}
}

func TestHashHardLinksOnly(t *testing.T) {
	base := t.TempDir()
	writeFixture(t, filepath.Join(base, "a"))
	if err := os.Link(filepath.Join(base, "a"), filepath.Join(base, "b")); err != nil {
		t.Fatal(err)
	}
	root := mustRoot(t, base)
	result, err := scanTree(root, base, func(e error) error { t.Error(e); return nil })
	if err != nil {
		t.Fatal(err)
	}
	h := newCandidateHasher(root, &result, func(e error) error { t.Error(e); return nil })
	h.read = func(*os.File, []byte) (int, error) { t.Fatal("hashed hard-link-only input"); return 0, nil }
	if err := h.hashCandidates(); err != nil {
		t.Fatal(err)
	}
	if len(hashGroups(result.files, true)) != 0 {
		t.Fatal("hard links are not copies")
	}
}

// Mutations are synchronous at discovery/read/validation boundaries, not timing races.
func TestHashExclusions(t *testing.T) {
	for _, mode := range []string{"before", "during", "after-prefix", "read-error", "short-read", "no-progress", "before-report", "missing-alias", "replacement"} {
		t.Run(mode, func(t *testing.T) {
			data := bytes.Repeat([]byte("x"), prefixBytes+1)
			root, result, base := hashFixture(t, map[string][]byte{"a": data, "b": data, "c": data})
			var diagnostics []error
			diagnose := func(e error) error { diagnostics = append(diagnostics, e); return nil }
			target := filepath.Join(base, "a")
			mutate := func() {
				if err := os.WriteFile(target, []byte("changed"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if mode == "before" {
				mutate()
			}
			if mode == "missing-alias" {
				// Add an alias, then rediscover so link-count metadata is consistent.
				if err := os.Link(target, filepath.Join(base, "alias")); err != nil {
					t.Fatal(err)
				}
				root = mustRoot(t, base)
				var err error
				result, err = scanTree(root, base, diagnose)
				if err != nil {
					t.Fatal(err)
				}
			}
			h := newCandidateHasher(root, &result, diagnose)
			readBytes := 0
			triggered := false
			h.read = func(f *os.File, p []byte) (int, error) {
				if f.Name() == "a" {
					switch mode {
					case "read-error":
						return 0, errors.New("injected read failure")
					case "short-read":
						return 0, io.EOF
					case "no-progress":
						return 0, nil
					}
				}
				n, e := f.Read(p)
				if f.Name() == "a" {
					readBytes += n
					if !triggered && (mode == "during" || mode == "after-prefix" && readBytes > prefixBytes) {
						triggered = true
						mutate()
					}
				}
				return n, e
			}
			if err := h.hashCandidates(); err != nil {
				t.Fatal(err)
			}
			switch mode {
			case "before-report":
				mutate()
			case "missing-alias":
				if err := os.Remove(filepath.Join(base, "alias")); err != nil {
					t.Fatal(err)
				}
			case "replacement":
				if err := os.Rename(target, filepath.Join(base, "old")); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(target, data, 0600); err != nil {
					t.Fatal(err)
				}
			}
			groups, err := validateCandidates(root, &result, diagnose)
			if err != nil || !result.incomplete || len(diagnostics) == 0 || len(groups) != 1 || len(groups[0]) != 2 {
				t.Fatalf("groups=%v incomplete=%v diagnostics=%v err=%v", groups, result.incomplete, diagnostics, err)
			}
			for _, f := range groups[0] {
				if f.aliases[0].name == "a" {
					t.Fatal("changed file survived")
				}
			}
		})
	}
}

func TestHashReducedToSingletonAndDiagnosticFailure(t *testing.T) {
	for _, fatal := range []bool{false, true} {
		root, result, base := hashFixture(t, map[string][]byte{"a": []byte("same"), "b": []byte("same")})
		if err := os.Remove(filepath.Join(base, "a")); err != nil {
			t.Fatal(err)
		}
		sentinel := errors.New("diagnostic failure")
		diagnose := func(error) error {
			if fatal {
				return sentinel
			}
			return nil
		}
		err := hashCandidates(root, &result, diagnose)
		if fatal {
			if !errors.Is(err, sentinel) {
				t.Fatal(err)
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		groups, err := validateCandidates(root, &result, diagnose)
		if err != nil || len(groups) != 0 || !result.incomplete {
			t.Fatalf("%v %v %v", groups, err, result.incomplete)
		}
	}
}
