# Changelog

## 0.2.0 — Unreleased

Implemented changes for the forthcoming release. Requirements are in SPEC.md;
verification evidence and outstanding environment checks are in ACCEPTANCE.md.
No v0.2.0 release has been created by this implementation assignment.

### Added

- Standalone `-v` and `--version` reporting, with `dev` for development builds
  and release-tag version injection through Go linker flags; no runtime Git needed.
- Equivalent `-b` and `--bytes` options to retain exact v0.1.0 byte-based reports.

### Changed

- Default logical/allocated sizes and recoverable totals use IEC binary units
  from B through EiB, with up to two decimal places and trailing zeros removed.
  Internal byte accounting remains exact.
- Consumers requiring the previous report text must select `--bytes` or `-b`.
  Duplicate detection, filesystem safety, ordering, and estimate policies remain
  unchanged.

## 0.1.0

Initial duplicate-reporting baseline, recorded by Git tag `v0.1.0`.

### Added

- Read-only recursive Linux duplicate detection using logical-size filtering,
  16 KiB SHA-256 prefix hashes, and full hashes for surviving larger candidates.
- Hard-link identity tracking, sorted absolute paths, quoted filenames, and
  deterministic retained-copy selection.
- Exact logical/allocated byte reports and nominal recoverable estimates,
  excluding redundant files with external or unobserved hard links from totals.
- Symlink-safe access, best-effort mutation validation, recoverable error
  diagnostics, and explicit complete/incomplete scan status.
- Standalone help, one-directory scanning, and `--` for hyphen-leading names.
- Standard-library-only Go implementation targeting Linux amd64 and arm64;
  verification evidence and environment limitations are recorded in ACCEPTANCE.md.
