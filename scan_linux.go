package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
)

// scanner owns indexes, but borrows the root. Operation fields enable deterministic
// failure tests without global hooks. Child descriptors belong to walkDirectory.
type scanner struct {
	result   scanResult
	files    map[fileID]*fileRecord
	paths    map[string]fileID
	visited  map[fileID]struct{}
	diagnose func(error) error
	names    func(*os.File, int) ([]string, error)
	metadata func(*os.File, string) (fileMetadata, error)
	open     func(*os.File, string, fileID) (*os.File, error)
	close    func(*os.File) error
}

// scanTree consumes a fresh root directory stream without closing it. Entry
// failures produce partial results; diagnostic failures abort and unwind ownership.
func scanTree(root *os.File, absoluteRoot string, diagnose func(error) error) (scanResult, error) {
	s := newScanner(diagnose)
	m, err := descriptorMetadata(root)
	if err != nil {
		return s.result, err
	}
	if m.kind != syscall.S_IFDIR {
		return s.result, fmt.Errorf("scan root is not a directory")
	}
	s.visited[m.id] = struct{}{}
	err = s.walkDirectory(root, absoluteRoot, nil, false)
	return s.result, err
}

func newScanner(diagnose func(error) error) *scanner {
	return &scanner{files: make(map[fileID]*fileRecord), paths: make(map[string]fileID), visited: make(map[fileID]struct{}), diagnose: diagnose,
		names: func(f *os.File, n int) ([]string, error) { return f.Readdirnames(n) }, metadata: metadataAt, open: openDirectory, close: closeFile}
}

// problem preserves quoted absolute context and makes incompleteness explicit.
func (s *scanner) problem(operation, path string, err error) error {
	s.result.incomplete = true
	return s.diagnose(&accessError{operation, path, err})
}

// walkDirectory uses bounded batches and depth-first recursion. Each owned
// descriptor closes at this call boundary, including during fatal unwinding.
// Live descriptors and suspended batches grow with depth, never file count.
func (s *scanner) walkDirectory(dir *os.File, path string, parents []directoryRef, owned bool) (err error) {
	if owned {
		defer func() {
			if e := s.close(dir); e != nil {
				err = errors.Join(err, s.problem("close directory", path, e))
			}
		}()
	}
	for {
		names, readErr := s.names(dir, 128)
		for _, name := range names {
			absolute := filepath.Join(path, name)
			if !validChild(name) {
				if err = s.problem("inspect", absolute, syscall.EINVAL); err != nil {
					return err
				}
				continue
			}
			m, e := s.metadata(dir, name)
			if e != nil {
				if err = s.problem("inspect", absolute, e); err != nil {
					return err
				}
				continue
			}
			switch m.kind {
			case syscall.S_IFREG:
				if err = s.recordFile(m, fileAlias{absolute, parents, name}); err != nil {
					return err
				}
			case syscall.S_IFDIR:
				if _, seen := s.visited[m.id]; seen {
					if err = s.problem("visit directory", absolute, fmt.Errorf("repeated directory identity")); err != nil {
						return err
					}
					continue
				}
				s.visited[m.id] = struct{}{}
				child, e := s.open(dir, name, m.id)
				if e != nil {
					if err = s.problem("open directory", absolute, e); err != nil {
						return err
					}
					continue
				}
				// Never append into a shared parent backing array.
				refs := make([]directoryRef, len(parents)+1)
				copy(refs, parents)
				refs[len(parents)] = directoryRef{name, m.id}
				if err = s.walkDirectory(child, absolute, refs, true); err != nil {
					return err
				}
			}
		}
		if readErr != nil {
			if errors.Is(readErr, io.EOF) {
				return nil
			}
			return s.problem("read directory", path, readErr)
		}
	}
}

// recordFile merges aliases without overwriting discovery metadata. Conflicting
// observations permanently exclude every affected identity; no retries occur.
func (s *scanner) recordFile(m fileMetadata, a fileAlias) error {
	r, exists := s.files[m.id]
	if !exists {
		r = &fileRecord{metadata: m}
		s.files[m.id] = r
		s.result.files = append(s.result.files, r)
	}
	conflict := validateMetadata(m, r.metadata)
	if old, seen := s.paths[a.absolute]; seen {
		if old != m.id {
			s.files[old].excluded = true
			r.excluded = true
			return s.problem("validate", a.absolute, fmt.Errorf("path identity changed"))
		}
		if conflict != nil {
			r.excluded = true
			return s.problem("validate", a.absolute, conflict)
		}
		return nil
	}
	s.paths[a.absolute] = m.id
	r.aliases = append(r.aliases, a)
	if uint64(len(r.aliases)) > r.metadata.links {
		conflict = fmt.Errorf("alias count exceeds link count")
	}
	if conflict != nil {
		r.excluded = true
		return s.problem("validate", a.absolute, conflict)
	}
	return nil
}
