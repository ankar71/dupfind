package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
)

// prefixBytes is the mandatory first-stage content window, in bytes.
const prefixBytes = 16384

// hashKey combines logical size and digest; digest equality accepts SHA-256's
// collision risk without a byte comparison.
type hashKey struct {
	size   uint64
	digest [32]byte
}

// groupBySize drops excluded identities and size singletons before any reads.
func groupBySize(files []*fileRecord) [][]*fileRecord {
	bySize := make(map[uint64][]*fileRecord)
	for _, f := range files {
		if !f.excluded {
			bySize[f.metadata.logical] = append(bySize[f.metadata.logical], f)
		}
	}
	var groups [][]*fileRecord
	for _, group := range bySize {
		if len(group) > 1 {
			groups = append(groups, group)
		}
	}
	return groups
}

// hashGroups rebuilds surviving groups after exclusions at either hash stage.
func hashGroups(files []*fileRecord, full bool) [][]*fileRecord {
	index := make(map[hashKey][]*fileRecord)
	for _, f := range files {
		digest, available := f.partial, f.hasPartial
		if full {
			digest, available = f.full, f.hasFull
		}
		if !f.excluded && available {
			key := hashKey{f.metadata.logical, digest}
			index[key] = append(index[key], f)
		}
	}
	var groups [][]*fileRecord
	for _, group := range index {
		if len(group) > 1 {
			groups = append(groups, group)
		}
	}
	return groups
}

// candidateHasher borrows root and owns one reusable bounded streaming buffer.
// read is a narrow seam for deterministic read failures and mutation tests.
type candidateHasher struct {
	root     *os.File
	result   *scanResult
	diagnose func(error) error
	buffer   []byte
	read     func(*os.File, []byte) (int, error)
}

// newCandidateHasher binds a discovery result and diagnostic sink to safe reads.
func newCandidateHasher(root *os.File, result *scanResult, diagnose func(error) error) *candidateHasher {
	return &candidateHasher{root, result, diagnose, make([]byte, 32*1024), func(f *os.File, p []byte) (int, error) { return f.Read(p) }}
}

// exclude permanently removes an identity without retrying another alias.
// A diagnostic write failure is fatal and propagated to the caller.
func (h *candidateHasher) exclude(f *fileRecord, operation, path string, err error) error {
	f.excluded = true
	h.result.incomplete = true
	return h.diagnose(&accessError{operation, path, err})
}

// hashFile opens at offset zero and checks discovery metadata before and after
// reading. Reads are bounded by the discovered size so a growing file cannot
// extend work indefinitely. A short read is an error, even with unchanged metadata.
// All descriptors close here, including on errors; hashes are published only on success.
func (h *candidateHasher) hashFile(record *fileRecord, full bool) (digest [32]byte, err error) {
	a := record.aliases[0]
	f, err := reopenRegular(h.root, a.parents, a.name, record.metadata)
	if err != nil {
		return digest, err
	}
	defer func() { err = errors.Join(err, closeFile(f)) }()
	remaining := record.metadata.logical
	if !full && remaining > prefixBytes {
		remaining = prefixBytes
	}
	hash := sha256.New()
	for remaining > 0 {
		count := uint64(len(h.buffer))
		if remaining < count {
			count = remaining
		}
		n, readErr := h.read(f, h.buffer[:int(count)])
		if n > 0 {
			_, _ = hash.Write(h.buffer[:n])
			remaining -= uint64(n)
		}
		if readErr != nil {
			if readErr == io.EOF && remaining == 0 {
				break
			}
			return digest, readErr
		}
		if n == 0 {
			return digest, io.ErrNoProgress
		}
	}
	m, err := descriptorMetadata(f)
	if err != nil {
		return digest, err
	}
	if err = validateMetadata(m, record.metadata); err != nil {
		return digest, err
	}
	copy(digest[:], hash.Sum(nil))
	return digest, nil
}

// hashCandidates implements size → prefix → full filtering sequentially. Small
// files reuse their complete prefix digest. Larger survivors reopen at offset
// zero, including the prefix again. Final alias validation is a separate step
// immediately before reporting; neither check provides a filesystem snapshot.
func hashCandidates(root *os.File, result *scanResult, diagnose func(error) error) error {
	return newCandidateHasher(root, result, diagnose).hashCandidates()
}

// hashCandidates updates hash availability only after each successful stage.
func (h *candidateHasher) hashCandidates() error {
	for _, group := range groupBySize(h.result.files) {
		for _, f := range group {
			digest, err := h.hashFile(f, false)
			if err != nil {
				if err = h.exclude(f, "hash prefix", f.aliases[0].absolute, err); err != nil {
					return err
				}
				continue
			}
			f.partial, f.hasPartial = digest, true
			if f.metadata.logical <= prefixBytes {
				f.full, f.hasFull = digest, true
			}
		}
	}
	for _, group := range hashGroups(h.result.files, false) {
		for _, f := range group {
			if f.metadata.logical <= prefixBytes {
				continue
			}
			digest, err := h.hashFile(f, true)
			if err != nil {
				if err = h.exclude(f, "hash full file", f.aliases[0].absolute, err); err != nil {
					return err
				}
				continue
			}
			f.full, f.hasFull = digest, true
		}
	}
	return nil
}

// validateCandidates checks every alias of full-hash duplicate candidates via
// safe parent walks and descriptor metadata. Any failed alias excludes the entire
// underlying file. Returned groups are rebuilt so new singletons disappear.
func validateCandidates(root *os.File, result *scanResult, diagnose func(error) error) ([][]*fileRecord, error) {
	h := newCandidateHasher(root, result, diagnose)
	for _, group := range hashGroups(result.files, true) {
		for _, f := range group {
			for _, a := range f.aliases {
				var err error
				if uint64(len(f.aliases)) > f.metadata.links {
					err = fmt.Errorf("alias count exceeds link count")
				} else {
					var opened *os.File
					opened, err = reopenRegular(root, a.parents, a.name, f.metadata)
					if err == nil {
						err = closeFile(opened)
					}
				}
				if err != nil {
					if err = h.exclude(f, "validate candidate", a.absolute, err); err != nil {
						return nil, err
					}
					break
				}
			}
		}
	}
	return hashGroups(result.files, true), nil
}
