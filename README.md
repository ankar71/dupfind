# DupFind

DupFind is a standalone Linux command-line utility that finds duplicate regular
files within a directory tree and estimates potentially recoverable space.
It reports duplicates without deleting, moving, or modifying scanned files.
Normal filesystem access-time updates may occur when files are read.

## Functionality

- Scans one directory recursively, including hidden entries and mounted filesystems.
- Compares contents regardless of filename, including empty and sparse files.
- Groups hard-link aliases by device and inode so they count as one underlying file.
- Reports every discovered absolute path in each duplicate group, logical and
  allocated bytes per file, and recoverable estimates per group and overall.
- Produces deterministic plain-text output with quoted paths and integer byte counts.
- Continues through accessible portions after entry failures and marks the scan
  incomplete when required metadata or contents cannot be validated.

Duplicate detection first filters by logical size, then by a SHA-256 hash of the
first 16 KiB (16,384 bytes). Surviving larger files receive a full-file SHA-256
hash; smaller files reuse their already complete hash. Matching sizes and full
hashes establish a duplicate group.

## Requirements and build

DupFind targets Linux amd64 and arm64. Building requires Go 1.24 or newer.
It uses only the Go standard library and needs no elevated privileges, external
runtime helpers, or network service. Access to mounted network filesystems is
handled by the operating system.

From the repository directory:

```sh
go build -o dupfind .
./dupfind --help
```

## Basic usage

```text
dupfind [--] <directory>
dupfind -h | --help
```

Supply exactly one absolute or relative directory path. Relative paths are
resolved against the current working directory. Use `--` before a directory
name beginning with a hyphen; help must be used alone.

```sh
./dupfind /path/to/data
./dupfind ./documents
./dupfind -- -archive
```

Reports go to stdout and diagnostics go to stderr. To save them separately,
choose output paths outside the scanned tree:

```sh
./dupfind /path/to/data > duplicates.txt 2> scan-errors.txt
```

| Exit status | Meaning |
| --- | --- |
| `0` | Complete scan, whether duplicates were found or not; also successful help |
| `1` | Incomplete scan or operational failure, including an inaccessible root |
| `2` | Invalid arguments or a missing, non-directory, or symlink-containing root |

An empty result prints `No duplicate files found.` and zero totals. A partial
scan ends with `Scan incomplete; results cover successfully validated files only.`
A fatal failure before report construction may produce only a stderr diagnostic.

## Understanding the report

For example, three independent files with identical contents and different
allocations could produce:

```text
Duplicate group 1 — 3 copies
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
```

**Logical bytes** describe file length. **Allocated bytes** come from Linux
`st_blocks * 512`, so sparse files can occupy less storage than their logical size.

Aliases are sorted by raw path bytes, and files are sorted by their first alias.
The first file in each group is marked `[retain]` for estimation purposes only;
DupFind performs no cleanup. Additional aliases appear as `Hard link:` entries.
Hard links alone do not form a duplicate group.

Estimates add the logical and allocated bytes of the other files, counting each
underlying file once. A file contributes only when its observed link count equals
the number of aliases discovered. Otherwise it is labelled
`[external or unobserved hard links; excluded from estimates]` and remains in the
report. The estimate assumes removal of every discovered alias of each counted
redundant file.

## Limitations

- **Linux only.** Other operating systems are not supported.
- **No cleanup or similarity matching.** DupFind reports exact-content duplicates;
  it does not delete files or find visually or semantically similar content.
- **No symlink traversal.** Symlinks beneath the root are skipped. A root path
  containing a symlink component is rejected, including paths such as `link/..`.
  FIFOs, sockets, and device entries are skipped.
- **Best-effort consistency.** Metadata and alias checks detect observable changes
  during scanning. Affected files are excluded without retries. Results are not a
  filesystem snapshot, and concurrent changes can escape detection.
- **Hash-based comparison.** SHA-256 collision risk is accepted; no byte-by-byte
  verification follows hashing.
- **Space estimates are nominal.** Shared or compressed extents, snapshots,
  filesystem overhead, and open file descriptors can affect actual freed space.
  Retaining the first sorted file does not necessarily maximize savings.
- **Sequential processing.** File contents use bounded streaming buffers, but
  metadata memory grows with the number of files and paths. There is no parallel
  hashing or persistent cache.
- **Fixed interface.** Version 0.1 has no multiple-root scans, filters, mount-boundary
  options, JSON output, progress display, or configurable retained-copy selection.

Runtime verification has passed on Linux amd64. Linux arm64 builds pass, but
arm64 runtime checks and checks using Go 1.24 specifically remain outstanding.
Real second-device, mount-boundary, and device-node fixtures were unavailable
in the verification environment. See [ACCEPTANCE.md](ACCEPTANCE.md) for the
coverage record and explicit limitations.

## Development

Run the automated tests and static checks from the repository directory:

```sh
go test ./...
go vet ./...
```

Tests use temporary directories and synthetic files. Permission tests require
an unprivileged account; environment-dependent checks report explicit skips.

The approved requirements are in [SPEC.md](SPEC.md), and the implementation plan
is in [PLAN.md](PLAN.md). The project also serves as a learning exercise in Go
and agentic software development.
