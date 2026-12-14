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
  allocated sizes per file, and recoverable estimates per group and overall.
- Produces deterministic plain-text output with quoted paths and IEC sizes by default;
  `-b` or `--bytes` preserves exact integer byte reports.
- Reports the application version with standalone `-v` or `--version`.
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
./dupfind --version
```

Ordinary source builds report `dupfind dev`. Release builds inject the verified
release Git tag through the Go linker, preserving its leading `v`. For example,
when building the verified `v0.2.0` tagged revision:

```sh
CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=v0.2.0" -o dupfind .
```

Both version aliases then print `dupfind v0.2.0` followed by a newline without
scanning. Git is not needed at runtime. See [CHANGELOG.md](CHANGELOG.md) for
release changes; v0.2.0 remains unreleased until the separate release procedure.

## Basic usage

```text
dupfind [-b | --bytes] [--] <directory>
dupfind -h | --help
dupfind -v | --version
```

Supply exactly one absolute or relative directory path. Relative paths are
resolved against the current working directory. Use `--` before a directory
name beginning with a hyphen. Help and version options must be used alone.
Byte options require a directory and must precede it and any `--`; repeated
byte aliases have the same effect as one. Options after the directory, combined
short options, and options with values are rejected. After `--`, the directory
is literal, even if named `-b`, `--help`, or `--version`.

```sh
./dupfind /path/to/data
./dupfind ./documents
./dupfind -- -archive
./dupfind --bytes /path/to/data
./dupfind -b -- -archive
./dupfind --version
```

Reports go to stdout and diagnostics go to stderr. To save them separately,
choose output paths outside the scanned tree:

```sh
./dupfind /path/to/data > duplicates.txt 2> scan-errors.txt
```

| Exit status | Meaning |
| --- | --- |
| `0` | Complete scan, whether duplicates were found or not; also successful help or version reporting |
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
    Logical: 8 KiB; allocated: 8 KiB
  File: "/data/b.bin"
    Logical: 8 KiB; allocated: 4 KiB
  File: "/data/c.bin"
    Logical: 8 KiB; allocated: 8 KiB
  Potentially recoverable: logical 16 KiB; allocated 12 KiB

Total potentially recoverable: logical 16 KiB; allocated 12 KiB
Allocated estimates may differ from actual freed space.
Scan complete.
```

Sizes use powers of 1024 and IEC units: B, KiB, MiB, GiB, TiB, PiB, and EiB.
Bytes display as integers; larger units round half up to at most two decimal
places, with trailing zeros removed. A value that rounds to 1024 in a unit
promotes to the next unit, up to EiB. Zero displays as `0 B`.

Accounting always uses exact integer bytes. Each file size, group estimate, and
overall total is rounded independently for display, so displayed components may
not sum to the displayed total. For example, two redundant 1530-byte files each
display `1.49 KiB`, but their exact 3060-byte total displays `2.99 KiB`.

Use `-b` or `--bytes` when exact counts or compatibility with v0.1.0 report text
are needed. The example then uses 8192 logical bytes per file, allocated counts
of 8192, 4096, and 8192 bytes, and totals of 16384 logical and 12288 allocated
bytes. Byte mode retains the literal `bytes` suffix, including `0 bytes` and
`1 bytes`. Formatting does not affect duplicate detection or space accounting.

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
- **Fixed interface.** Version 0.2.0 has no multiple-root scans, filters, mount-boundary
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
