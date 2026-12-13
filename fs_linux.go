package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// openPath is Linux O_PATH, absent from syscall's generated amd64 constants.
// Its Linux UAPI value is identical on amd64 and arm64. Combined with O_NOFOLLOW
// it obtains metadata for a symlink itself without following it or opening a
// special object for I/O. Such descriptors cannot read directory/file contents.
const openPath = 0x200000

// accessError adds operation/path context while preserving errors.Is behavior.
// Nested os.PathErrors are rendered with quoted paths as well.
type accessError struct {
	operation, path string
	cause           error
}

// Error renders the operation and quoted path without exposing raw path bytes.
func (e *accessError) Error() string {
	return e.operation + " " + strconv.Quote(e.path) + ": " + safeError(e.cause)
}

// Unwrap retains the underlying errno for errors.Is and root-status selection.
func (e *accessError) Unwrap() error { return e.cause }

// safeError quotes paths in errors returned by os.File operations, including
// every branch of cleanup joins. Semicolon separators preserve all failures on
// one diagnostic line. Rendering does not change error identity or unwrapping.
// Raw syscall errors have no path; internal helpers never interpolate raw paths.
func safeError(err error) string {
	if e, ok := err.(*os.PathError); ok {
		return e.Op + " " + strconv.Quote(e.Path) + ": " + safeError(e.Err)
	}
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		var messages []string
		for _, cause := range joined.Unwrap() {
			if cause != nil {
				messages = append(messages, safeError(cause))
			}
		}
		return strings.Join(messages, "; ")
	}
	return err.Error()
}

// metadataFromStat decodes Linux metadata, rejecting impossible sizes, allocation,
// link counts, and nanosecond fields. Zero allocated bytes are valid for sparse
// files. A nil stat represents unavailable required metadata, not zero allocation.
func metadataFromStat(st *syscall.Stat_t) (fileMetadata, error) {
	if st == nil {
		return fileMetadata{}, fmt.Errorf("missing metadata")
	}
	if st.Size < 0 || st.Blocks < 0 || st.Nlink == 0 {
		return fileMetadata{}, fmt.Errorf("invalid size, allocation, or link count")
	}
	if st.Mtim.Nsec < 0 || st.Mtim.Nsec >= 1e9 || st.Ctim.Nsec < 0 || st.Ctim.Nsec >= 1e9 {
		return fileMetadata{}, fmt.Errorf("invalid nanosecond timestamp")
	}
	allocated, err := checkedMultiply(uint64(st.Blocks), 512)
	if err != nil {
		return fileMetadata{}, err
	}
	return fileMetadata{
		id: fileID{uint64(st.Dev), st.Ino}, kind: st.Mode & syscall.S_IFMT,
		logical: uint64(st.Size), allocated: allocated, links: uint64(st.Nlink),
		modified: fileTime{st.Mtim.Sec, st.Mtim.Nsec}, changed: fileTime{st.Ctim.Sec, st.Ctim.Nsec},
	}, nil
}

// descriptorMetadata reads metadata for the opened object, never its pathname.
// The caller retains ownership of f and must keep it open during this operation.
func descriptorMetadata(f *os.File) (fileMetadata, error) {
	var st syscall.Stat_t
	if err := syscall.Fstat(int(f.Fd()), &st); err != nil {
		return fileMetadata{}, &accessError{"stat", f.Name(), err}
	}
	m, err := metadataFromStat(&st)
	if err != nil {
		return fileMetadata{}, &accessError{"metadata", f.Name(), err}
	}
	return m, nil
}

// validateMetadata compares all required discovery fields. It performs no retry
// and ignores atime by construction. Matching observations are not a snapshot
// guarantee: changes after validation or invisible to metadata remain possible.
func validateMetadata(got, expected fileMetadata) error {
	if got != expected {
		return fmt.Errorf("file metadata changed since discovery")
	}
	return nil
}

// validChild restricts descriptor-relative child access to a single entry. Root
// resolution separately permits dot and dot-dot, processing them in input order.
func validChild(name string) bool {
	return name != "" && name != "." && name != ".." && !strings.ContainsAny(name, "/\x00")
}

// openAt borrows parent and returns an owned descriptor. name must be a single
// component (possibly dot/dot-dot during root resolution). No-follow protection
// applies to the actual open, closing the check-then-open symlink race. CLOEXEC
// prevents descriptor inheritance if process-launching code is ever added.
func openAt(parent *os.File, name string, flags int) (*os.File, error) {
	if name == "" || strings.ContainsAny(name, "/\x00") {
		return nil, &accessError{"open", name, syscall.EINVAL}
	}
	fd, err := syscall.Openat(int(parent.Fd()), name, flags|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, &accessError{"open", name, err}
	}
	return os.NewFile(uintptr(fd), name), nil
}

// closeFile closes an owned descriptor once and quotes any close error. Callers
// join cleanup errors with the primary failure rather than retrying close.
func closeFile(f *os.File) error {
	if err := f.Close(); err != nil {
		return &accessError{"close", f.Name(), err}
	}
	return nil
}

// metadataAt inspects a single child without following symlinks or opening special
// files for content access. It borrows parent and closes its temporary descriptor.
// Traversal can use kind to skip symlinks/FIFOs/devices without treating them as errors.
func metadataAt(parent *os.File, name string) (m fileMetadata, err error) {
	if !validChild(name) {
		return m, &accessError{"inspect", name, syscall.EINVAL}
	}
	f, err := openAt(parent, name, openPath)
	if err != nil {
		return m, err
	}
	defer func() { err = errors.Join(err, closeFile(f)) }()
	return descriptorMetadata(f)
}

// openDirectory opens a readable child directory and verifies its discovery
// identity before returning it. The caller owns the result and must close it;
// parent remains borrowed. O_DIRECTORY rejects FIFO and symlink replacements.
func openDirectory(parent *os.File, name string, expected fileID) (*os.File, error) {
	return openExpectedDirectory(parent, name, expected, syscall.O_RDONLY)
}

// openExpectedDirectory also supports metadata-only parent walks. Directory
// identity/type are checked, not timestamps: unrelated child updates need not
// invalidate access to a still-identical parent directory. It borrows parent;
// the caller owns the returned descriptor, and failures close any new descriptor.
func openExpectedDirectory(parent *os.File, name string, expected fileID, flags int) (*os.File, error) {
	if !validChild(name) {
		return nil, &accessError{"open directory", name, syscall.EINVAL}
	}
	f, err := openAt(parent, name, flags|syscall.O_DIRECTORY)
	if err != nil {
		return nil, err
	}
	m, err := descriptorMetadata(f)
	if err == nil && (m.kind != syscall.S_IFDIR || m.id != expected) {
		err = fmt.Errorf("directory identity changed")
	}
	if err != nil {
		return nil, errors.Join(&accessError{"validate directory", name, err}, closeFile(f))
	}
	return f, nil
}

// openRegular opens a single discovered regular file for reading. O_NONBLOCK
// prevents a replacement FIFO from hanging the open; O_NOFOLLOW rejects symlinks.
// The descriptor must match all discovery metadata before any content is read.
// The caller owns a successful result and must validate again after reading.
func openRegular(parent *os.File, name string, expected fileMetadata) (*os.File, error) {
	if !validChild(name) || expected.kind != syscall.S_IFREG {
		return nil, &accessError{"open regular file", name, syscall.EINVAL}
	}
	// Inspect first so already-visible special objects are never opened for I/O.
	observed, err := metadataAt(parent, name)
	if err != nil {
		return nil, err
	}
	if err := validateMetadata(observed, expected); err != nil {
		return nil, &accessError{"validate", name, err}
	}
	return openVerifiedRegular(parent, name, expected)
}

// openVerifiedRegular is the final open-and-check boundary after inspection.
// Keeping this step separate lets tests replace an inspected entry deterministically
// before the actual open, without timing sleeps or global test hooks. It borrows
// parent, transfers a matching descriptor to the caller, and closes mismatches.
func openVerifiedRegular(parent *os.File, name string, expected fileMetadata) (*os.File, error) {
	if !validChild(name) || expected.kind != syscall.S_IFREG {
		return nil, &accessError{"open regular file", name, syscall.EINVAL}
	}
	f, err := openAt(parent, name, syscall.O_RDONLY|syscall.O_NONBLOCK)
	if err != nil {
		return nil, err
	}
	m, err := descriptorMetadata(f)
	if err == nil {
		err = validateMetadata(m, expected)
	}
	if err != nil {
		return nil, errors.Join(&accessError{"validate", name, err}, closeFile(f))
	}
	return f, nil
}

// directoryRef records one root-relative parent component and its observed
// identity. Names must be single entries; no absolute or dot-dot path can escape
// the anchored walk. These records do not own descriptors.
type directoryRef struct {
	name string
	id   fileID
}

// reopenRegular walks recorded parents from a borrowed root, checking each
// identity, then opens the expected regular file. It closes intermediate parents
// and transfers only the file descriptor to its caller. No unchecked absolute
// path is resolved, and no retry is attempted on disappearance or replacement.
func reopenRegular(root *os.File, parents []directoryRef, name string, expected fileMetadata) (result *os.File, err error) {
	parent := root
	defer func() {
		if parent != root {
			err = errors.Join(err, closeFile(parent))
		}
		if err != nil && result != nil {
			err = errors.Join(err, closeFile(result))
			result = nil
		}
	}()
	for _, ref := range parents {
		next, openErr := openExpectedDirectory(parent, ref.name, ref.id, openPath)
		if openErr != nil {
			return nil, openErr
		}
		if parent != root {
			if closeErr := closeFile(parent); closeErr != nil {
				parent = next
				return nil, closeErr
			}
		}
		parent = next
	}
	return openRegular(parent, name, expected)
}

// invalidRoot classifies missing, non-directory, and symlink roots as CLI input
// errors. Permission/resource/I/O failures remain operational errors (status 1).
func invalidRoot(err error) bool {
	return errors.Is(err, syscall.ENOENT) || errors.Is(err, syscall.ENOTDIR) || errors.Is(err, syscall.ELOOP)
}

// openRoot validates components in their original order from / or an anchored
// working-directory descriptor. It never cleans away link/.. before opening link.
// Intermediate O_PATH descriptors require search permission, not directory read
// permission; the final root is opened readably for subsequent traversal. Only
// after validation is the absolute display path cleaned. The caller owns the
// returned descriptor; every intermediate descriptor is closed here, even on
// failure. Errors carry the quoted original path and preserve errno classification.
func openRoot(path string) (root *os.File, absolute string, err error) {
	defer func() {
		if err != nil {
			err = &accessError{"open root", path, err}
		}
	}()
	if path == "" {
		return nil, "", syscall.ENOENT
	}
	anchor := "."
	if filepath.IsAbs(path) {
		anchor = "/"
	}
	fd, err := syscall.Open(anchor, openPath|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, "", err
	}
	current := os.NewFile(uintptr(fd), anchor)
	defer func() {
		err = errors.Join(err, closeFile(current))
		if err != nil && root != nil {
			err = errors.Join(err, closeFile(root))
			root = nil
			absolute = ""
		}
	}()
	for _, component := range strings.Split(path, "/") {
		if component == "" {
			continue
		}
		next, openErr := openAt(current, component, openPath|syscall.O_DIRECTORY)
		if openErr != nil {
			return nil, "", openErr
		}
		closeErr := closeFile(current)
		current = next
		if closeErr != nil {
			return nil, "", closeErr
		}
	}
	root, err = openAt(current, ".", syscall.O_RDONLY|syscall.O_DIRECTORY)
	if err != nil {
		return nil, "", err
	}
	absolute = filepath.Clean(path)
	if !filepath.IsAbs(path) {
		// syscall.Getwd avoids trusting a symlink-containing PWD environment variable.
		cwd, cwdErr := syscall.Getwd()
		if cwdErr != nil {
			return root, "", cwdErr
		}
		absolute = filepath.Join(cwd, path)
	}
	return root, absolute, nil
}
