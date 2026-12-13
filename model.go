package main

import (
	"fmt"
	"math"
)

// fileID identifies an underlying file across mounted filesystems. Inode numbers
// alone are not unique across devices; hard-link aliases share both fields.
type fileID struct {
	device uint64
	inode  uint64
}

// fileTime preserves seconds and nanoseconds separately to avoid overflowing a
// single nanosecond count for filesystem timestamps far from the Unix epoch.
type fileTime struct {
	seconds     int64
	nanoseconds int64
}

// fileMetadata is a validated observation, not a filesystem snapshot. Sizes are
// nonnegative integer bytes; allocated is st_blocks * 512, not filesystem block
// size. kind contains only the Linux file type bits. Access time is deliberately
// absent because ordinary reads may update it. Equality covers every field
// required for best-effort mutation detection, including allocation and links.
type fileMetadata struct {
	id        fileID
	kind      uint32
	logical   uint64
	allocated uint64
	links     uint64
	modified  fileTime
	changed   fileTime
}

// checkedAdd adds byte quantities without allowing unsigned wraparound. Overflow
// is an operational failure; callers must not use a partial or wrapped estimate.
func checkedAdd(a, b uint64) (uint64, error) {
	if b > math.MaxUint64-a {
		return 0, fmt.Errorf("byte total overflow")
	}
	return a + b, nil
}

// checkedMultiply converts or scales byte quantities with overflow detection.
func checkedMultiply(a, b uint64) (uint64, error) {
	if b != 0 && a > math.MaxUint64/b {
		return 0, fmt.Errorf("byte multiplication overflow")
	}
	return a * b, nil
}

// fileAlias separates display paths from immutable, root-relative access data.
type fileAlias struct {
	absolute string
	parents  []directoryRef
	name     string
}

// fileRecord represents one identity. Exclusion is permanent after conflicting observations.
type fileRecord struct {
	metadata fileMetadata
	aliases  []fileAlias
	excluded bool
	// Hash availability is explicit because an all-zero digest is a valid value.
	partial, full       [32]byte
	hasPartial, hasFull bool
}

// scanResult retains discovery observations; incomplete does not imply fatal failure.
type scanResult struct {
	files      []*fileRecord
	incomplete bool
}
