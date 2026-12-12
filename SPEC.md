# DupFind v0.1 specification

## 1. Project overview

1.1. DupFind is a standalone Linux command-line utility written in Go that identifies duplicate regular files within a supplied directory tree.

1.2. Version 0.1 reports duplicates and estimates potentially recoverable space; it does not perform cleanup.

## 2. Functional requirements

2.1. Accept one directory argument and recursively scan its subdirectories, including hidden entries and mounted filesystems.

2.2. Compare contents regardless of filename using exactly these stages, after deduplicating hard-link identities:
- Group by logical size; eliminate groups with only one distinct underlying file.
- Hash the first 16 KiB (16,384 bytes) of each remaining file with SHA-256, or its entire contents if smaller. Eliminate singleton `(size, partial hash)` groups.
- For files larger than 16 KiB in surviving groups, calculate full-file SHA-256. For files of 16 KiB or less, reuse the already complete hash without hashing again.
Matching logical sizes and full SHA-256 hashes are sufficient evidence of duplication. No byte-by-byte verification is performed.

2.3. Report groups containing at least two distinct underlying files with matching sizes and full hashes.

2.4. Report every discovered absolute path in each group, grouping hard-link aliases under one underlying file. For each underlying file report logical bytes (`st_size`) and allocated bytes (`st_blocks * 512`); do not substitute the filesystem block size for 512.

2.5. Report logical and allocated recoverable estimates per group and overall, using 5.3. Count each underlying file once, retain one, and account for differing allocations among equal-content files. All sizes and totals are integer bytes.

2.6. Never write to, modify, move, or delete scanned files. Ordinary filesystem-managed access-time updates from reads are permitted (10.10).

2.7. Never follow symbolic links. Reject a root path containing a symbolic-link component; skip symlink entries beneath the root.

2.8. Identify hard links by `(device, inode)`. Record all discovered aliases and the link count; aliases are not independent copies.

2.9. Report inaccessible entries and continue through accessible portions where possible. Exclude files whose required metadata or contents cannot be validated.

## 3. Non-functional requirements

3.1. Use only the Go standard library, with no external runtime helpers or third-party dependencies.

3.2. Make no application network requests and require no network service. Traversing a user-mounted network filesystem is permitted; its I/O is managed by the operating system.

3.3. Target Linux amd64 and arm64 with Go 1.24 or newer. Use standard-library Linux interfaces and require no elevated privileges.

3.4. Use sequential scanning/hashing and bounded streaming buffers, never loading entire file contents into memory. Metadata may grow with the number of discovered files and paths. No fixed throughput target or maximum tree size is imposed for v0.1; results must not depend on traversal order for an unchanged tree. Detect numeric overflow in totals and report failure rather than wrapping values.

## 4. Command-line interface

4.1. Invocation: `dupfind [--] <directory>`. Accept exactly one positional argument; `--` permits directory names beginning with a hyphen.

4.2. Accept absolute or relative paths and report absolute paths. Resolve relative paths against the working directory. Check root components for symlinks before lexical normalization can hide a component such as `link/..`.

4.3. Support `-h` and `--help` as sole arguments, printing usage to stdout and exiting 0. Reject unknown flags, missing arguments, and extra arguments with a diagnostic and usage on stderr. No other flags are provided.

4.4. Exit 0 for a complete scan, whether duplicates exist or not; exit 1 for an incomplete scan or operational failure; exit 2 for invalid CLI syntax or an invalid root (missing, non-directory, or containing a symlink). An existing but inaccessible root is an operational failure. Duplicate findings alone do not signal failure.

## 5. Expected output with an example

5.1. Write a deterministic plain-text report to stdout and diagnostics to stderr. Quote paths with Go `strconv.Quote`, including in diagnostics, so embedded control characters do not create misleading report lines. Sort aliases by raw path bytes, underlying files by their first alias, and groups by their first file's first alias. Number groups from 1. Mark the retained file; label additional aliases `Hard link:`.

5.2. Use the following layout. This example has three independent files with identical 8192-byte contents, different allocations, and no external hard links:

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

5.3. Select the first sorted underlying file as the retained copy. For each other file, include its logical and allocated bytes in recoverable totals only if its observed link count equals its number of discovered aliases. This assumes removal of every discovered alias of each counted redundant file. If the link count exceeds discovered aliases, label the file `[external or unobserved hard links; excluded from estimates]`; still report it as a duplicate. With no such exclusions, logical savings are `(n - 1) * size`; allocated savings are the sum of allocated bytes of the redundant files, not a multiple of any single file's allocation. Sum group estimates for overall totals.

5.4. Use decimal integer bytes throughout, with no automatic unit conversion. Separate groups with a blank line. With no groups, print `No duplicate files found.` followed by the totals, allocated-estimate caveat, and completion line. For a partial scan replace `Scan complete.` with `Scan incomplete; results cover successfully validated files only.` A fatal error before a report can be produced requires only a stderr diagnostic.

## 6. Error handling

6.1. Diagnose an invalid or inaccessible root with its quoted path and reason, using the exit statuses in 4.4.

6.2. Diagnose per-entry metadata, directory-read, open, and read failures with the quoted path, failed operation, and reason. Continue elsewhere; any such failure makes the scan incomplete.

6.3. Exclude unreadable or incompletely hashed files from confirmed groups and totals. Recompute groups after exclusions; groups reduced to one underlying file disappear. Missing or invalid allocation metadata is an error, not zero allocated bytes.

6.4. Compare device, inode, type, logical size, nanosecond modification/change times, link count, and allocation metadata against discovery metadata before and after each hashing stage and before reporting candidates. Revalidate reported alias identities. On detected changes or disappearance, exclude the affected underlying file, diagnose it, and mark the scan incomplete. Do not retry. This is best-effort consistency, not a snapshot guarantee.

6.5. Prevent symlink traversal during actual directory and file opens, including replacement races, using standard-library Linux descriptor-relative/no-follow operations. Verify opened objects are the expected regular files before reading; do not block reading a replacement FIFO. A detected unsafe replacement is a scan error. Unexpected directory cycles are skipped with a diagnostic and incomplete status.

## 7. Edge cases

7.1. Empty trees and trees without duplicates produce no groups and zero totals.

7.2. Same filenames or sizes alone do not imply duplication. Same-size files with equal first 16 KiB but different full hashes must not be grouped together. SHA-256 collision risk is explicitly accepted.

7.3. Hard links alone produce no duplicate group. External or unobserved aliases affect estimates as specified in 5.3, even when discovered copies are otherwise identical.

7.4. Skip symlinks, dangling links, and symlink cycles without treating their presence as errors. Reject symlinks in the root path. Skip non-regular entries such as FIFOs, sockets, and devices without reading them or treating their presence as errors.

7.5. Include zero-length files as duplicates when distinct underlying files exist, even if savings are zero. Read sparse files by their logical contents, including zero-filled holes; report their actual allocation separately. Cross mount points; track visited directory identities to avoid cycles. Escape unusual filenames as specified in 5.1.

## 8. Acceptance criteria

8.1. Equal-content files with different names in nested directories form one group with absolute paths and correct logical and allocated bytes.

8.2. Same-name and same-size fixtures with different full hashes are not grouped together. Large files with matching prefixes but different tails are separated after full hashing.

8.3. Two hard links plus one independent identical file count as two copies, displaying all three paths. Hard links alone produce no group. Repeat across devices to verify inode numbers alone do not establish identity.

8.4. File/directory symlinks and dangling links are skipped, symlink root components are rejected, and replacement-race checks prevent traversal. FIFOs and devices are not read and do not hang scans.

8.5. Under an account lacking access to selected entries, the scan diagnoses failures, continues accessible work, marks results incomplete, and exits 1.

8.6. Verify different allocations within one group, zero-allocation sparse files where supported, external hard links, and deterministic retained-copy selection. The example totals are logical 16384 and allocated 12288 bytes. No underlying file or alias is double-counted.

8.7. Scanning performs no writes to scanned files and preserves contents, names, locations, and hard-link relationships. Filesystem-managed access-time changes do not violate this criterion.

8.8. Empty trees and no-duplicate trees yield zero totals and exit 0. Verify help, `--`, invalid arguments/root paths, and stderr/stdout separation against section 4.

8.9. Build with only standard-library dependencies; run without application network access or external helper programs.

8.10. Verify the hashing stages with files of 0, 16383, 16384, and 16385 bytes: size singletons are not hashed; candidates at or below 16384 bytes are hashed once; larger partial-hash singletons receive no full hash; only surviving larger candidates receive full hashing.

8.11. Detectable mutations and disappearing files are excluded without retries, leaving only validated groups and incomplete status. Verify deterministic ordering, quoted unusual filenames, all byte units, and overflow failure behavior.

## 9. Features excluded from version 0.1

9.1. Automatic or interactive deletion, moving, modification, or replacement of duplicates with links.

9.2. Similarity or perceptual matching.

9.3. Application network services, cloud integrations, and third-party dependencies.

9.4. Following symlinks or counting hard-link aliases as independent copies.

9.5. Byte-by-byte verification after hashing; it may become an optional feature later.

9.6. Automatic magnitude-based units such as kB, MB, or GB.

9.7. JSON output, progress displays, version flags, multiple roots, filtering flags, mount-boundary options, and configurable retained-copy selection.

9.8. Parallel hashing, persistent caches, filesystem snapshots, mutation retries, privileged access-time suppression, shared-extent analysis, and guaranteed physical-space reclamation.

## 10. Resolved decisions and remaining ambiguities

10.1. **Comparison strategy — user decision:** Size filtering, 16 KiB SHA-256 prefix filtering, and full SHA-256 for surviving larger candidates are mandatory. Small-file hashes are reused. Size plus full hash suffices; byte comparison is excluded. This reduces I/O while explicitly accepting hash collision risk instead of the stronger, more expensive byte-comparison alternative. Full hashing of larger files covers the entire file, including its prefix.

10.2. **Space accounting — user decision and resolved policy:** Report both logical and allocated bytes, including both recoverable estimates. Use Linux `st_blocks * 512` for per-file allocation. Retain the lexicographically first file rather than choosing by allocation: this is stable and easy to explain, though it does not maximize savings. Known external/unobserved hard links exclude a redundant file from both estimates because removing discovered aliases cannot reclaim it; assuming every discovered file is reclaimable would overstate savings. Retention and estimates are hypothetical, never cleanup instructions executed by the tool.

10.3. **Hard-link presentation:** Show every discovered alias, sorted under one underlying file. This gives users complete paths while preventing double-counting; a representative-only display would conceal aliases needed to reclaim space.

10.4. **Report format:** Use deterministic text, quoted paths, stdout reports, and stderr diagnostics. The user requires integer bytes, so magnitude-based units are excluded. Explicit no-duplicate and incomplete messages distinguish successful empty results from partial scans. JSON is deferred to keep v0.1 small.

10.5. **CLI contract:** One root, help, and `--` follow familiar Unix conventions. Status 0 means successful completion rather than absence of duplicates; statuses 1 and 2 distinguish operational failures from input errors. A grep-style finding-dependent status was considered but would conflate findings with scan success for this reporting utility.

10.6. **Concurrent changes:** Validate metadata and opened identities, skip detected changes, and do not retry. Retrying adds complexity and can loop on active files; snapshots would provide stronger consistency but exceed v0.1. Changes that evade metadata checks or occur after validation remain possible. Reports describe observed state, not an atomic filesystem snapshot.

10.7. **Traversal:** Include hidden entries and cross mounts to honor recursive directory scanning without hidden exceptions. Reject root-path symlinks and enforce no-follow opens; resolving the root symlink would weaken the user's prohibition. Skip special files because they are not ordinary stored content and may block or have side effects. Track directory identities to terminate unusual mount cycles. Mounted remote storage is allowed without application networking; restricting to local filesystem types would add surprising scope rules.

10.8. **Empty files:** Include them because their contents are identical; zero savings are still valid. Excluding them would create an undocumented exception to duplicate detection.

10.9. **Compatibility and scale:** Go 1.24+ and Linux amd64/arm64 define the initial target. Sequential streaming keeps memory and I/O behavior simple; metadata is held in memory. Parallelism and disk-backed indexing are deferred until measured needs justify them. No arbitrary performance threshold blocks initial implementation.

10.10. **Read-only semantics:** Prohibit application writes, while allowing normal kernel access-time updates. Requiring suppression could demand privileges or fail on some filesystems; no access-time restoration is attempted because that itself writes metadata.

10.11. **Allocated-space ambiguity and limits:** The new dual-size requirement raises questions that generic allocation metadata cannot fully answer: compressed/shared/reflink extents, snapshots, delayed allocation, filesystem metadata overhead, and open file descriptors can change or delay actual reclaimed space. Adopt the explicit nominal estimate in 5.3 and always print the caveat in 5.2. Do not infer unique physical ownership from block counts or promise actual freed bytes. Accurate physical reclamation remains filesystem-dependent and outside v0.1; no unresolved policy prevents implementation.
