# DupFind v0.2.0 specification

Proposed requirements for human review under task 005. The implementation and
README still describe v0.1.0; this document does not claim v0.2.0 is implemented.
The detailed policies in 10.12–10.14 are review proposals, not prior user decisions.

## 1. Project overview

1.1. DupFind is a standalone Linux command-line utility written in Go that identifies duplicate regular files within a supplied directory tree.

1.2. Version 0.2.0 reports duplicates and estimates potentially recoverable space; it does not perform cleanup.

## 2. Functional requirements

2.1. Accept one directory argument and recursively scan its subdirectories, including hidden entries and mounted filesystems.

2.2. Compare contents regardless of filename using exactly these stages, after deduplicating hard-link identities:
- Group by logical size; eliminate groups with only one distinct underlying file.
- Hash the first 16 KiB (16,384 bytes) of each remaining file with SHA-256, or its entire contents if smaller. Eliminate singleton `(size, partial hash)` groups.
- For files larger than 16 KiB in surviving groups, calculate full-file SHA-256. For files of 16 KiB or less, reuse the already complete hash without hashing again.
Matching logical sizes and full SHA-256 hashes are sufficient evidence of duplication. No byte-by-byte verification is performed.

2.3. Report groups containing at least two distinct underlying files with matching sizes and full hashes.

2.4. Report every discovered absolute path in each group, grouping hard-link aliases under one underlying file. For each underlying file report logical size (`st_size` bytes) and allocated size (`st_blocks * 512` bytes), formatted according to 5.4; do not substitute the filesystem block size for 512.

2.5. Report logical and allocated recoverable estimates per group and overall, using 5.3. Count each underlying file once, retain one, and account for differing allocations among equal-content files. All sizes and totals remain exact integer bytes internally; presentation follows 5.4.

2.6. Never write to, modify, move, or delete scanned files. Ordinary filesystem-managed access-time updates from reads are permitted (10.10).

2.7. Never follow symbolic links. Reject a root path containing a symbolic-link component; skip symlink entries beneath the root.

2.8. Identify hard links by `(device, inode)`. Record all discovered aliases and the link count; aliases are not independent copies.

2.9. Report inaccessible entries and continue through accessible portions where possible. Exclude files whose required metadata or contents cannot be validated.

## 3. Non-functional requirements

3.1. Use only the Go standard library, with no external runtime helpers or third-party dependencies.

3.2. Make no application network requests and require no network service. Traversing a user-mounted network filesystem is permitted; its I/O is managed by the operating system.

3.3. Target Linux amd64 and arm64 with Go 1.24 or newer. Use standard-library Linux interfaces and require no elevated privileges.

3.4. Use sequential scanning/hashing and bounded streaming buffers, never loading entire file contents into memory. Metadata may grow with the number of discovered files and paths. No fixed throughput target or maximum tree size is imposed for v0.2.0; results must not depend on traversal order for an unchanged tree. Detect numeric overflow in totals and report failure rather than wrapping values.

## 4. Command-line interface

4.1. Scan invocation: `dupfind [-b | --bytes] [--] <directory>`. Accept exactly one positional argument; `--` ends option parsing and permits directory names beginning with a hyphen. Byte options must precede the directory and any `--`. Repeated byte options (including mixed aliases) are accepted and have the same effect as one. Options after the directory, combined short options, and options with values are invalid. After `--`, the one directory is interpreted literally, even if named `-b`, `--version`, or `--help`.

4.2. Accept absolute or relative paths and report absolute paths. Resolve relative paths against the working directory. Check root components for symlinks before lexical normalization can hide a component such as `link/..`.

4.3. Support `-h` and `--help` as sole arguments, printing usage to stdout and exiting 0. Reject unknown flags, missing arguments, and extra arguments with a diagnostic and usage on stderr. Support `-v` and `--version` only as sole arguments as specified in 4.5. Help or version mixed with any other argument is invalid (except when interpreted as a literal directory after `--`). Support `-b` and `--bytes` for scans as specified in 4.6. No other flags are provided.

4.4. Exit 0 for successful help or version reporting and for a complete scan, whether duplicates exist or not; exit 1 for an incomplete scan or operational failure; exit 2 for invalid CLI syntax or an invalid root (missing, non-directory, or containing a symlink). An existing but inaccessible root is an operational failure. Duplicate findings alone do not signal failure.

4.5. `dupfind -v` and `dupfind --version` produce exactly `dupfind <version>` followed by one newline on stdout, with no stderr output on success. Development builds use `dev` (thus `dupfind dev`). Release builds support Go linker-flag injection of the exact release Git tag, preserving its leading `v` (thus `dupfind v0.2.0` for tag `v0.2.0`). Version reporting must return before root validation or scanning and must require neither Git nor any other runtime helper. A write failure is an operational failure (status 1), diagnosed on stderr if possible, consistently with help/report output failures.

4.6. `-b` and `--bytes` select exact decimal integer byte reporting with the literal suffix ` bytes`, including `0 bytes` and `1 bytes`, preserving v0.1.0 report output for the same validated scan. Without either option, use human-readable IEC sizes. These options affect presentation only, not discovery, comparison, estimates, ordering, diagnostics, or scan exit statuses. They require a directory; alone they are invalid syntax.

## 5. Expected output with an example

5.1. Write a deterministic plain-text report to stdout and diagnostics to stderr. Quote paths with Go `strconv.Quote`, including in diagnostics, so embedded control characters do not create misleading report lines. Sort aliases by raw path bytes, underlying files by their first alias, and groups by their first file's first alias. Number groups from 1. Mark the retained file; label additional aliases `Hard link:`.

5.2. Use the following default layout. This example has three independent files with identical 8192-byte contents, different allocations, and no external hard links:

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

5.3. Select the first sorted underlying file as the retained copy. For each other file, include its logical and allocated bytes in recoverable totals only if its observed link count equals its number of discovered aliases. This assumes removal of every discovered alias of each counted redundant file. If the link count exceeds discovered aliases, label the file `[external or unobserved hard links; excluded from estimates]`; still report it as a duplicate. With no such exclusions, logical savings are `(n - 1) * size`; allocated savings are the sum of allocated bytes of the redundant files, not a multiple of any single file's allocation. Sum group estimates for overall totals.

5.4. Default size presentation uses `B`, `KiB`, `MiB`, `GiB`, `TiB`, `PiB`, and `EiB`, with successive units equal to 1024 of the preceding unit. Choose the largest unit whose byte magnitude does not exceed the value, capped at EiB; zero uses B. Bytes are decimal integers. Larger units are rounded to the nearest hundredth, with exact halfway values rounded up; omit unnecessary trailing fractional zeros and the decimal point when integral. Use a period as decimal separator, no grouping separators, and exactly one space between number and unit, independent of locale. If rounding produces 1024 in a unit below EiB, promote to the next unit and round from the original exact byte value. Apply this uniformly to each file's logical and allocated sizes, each group's estimates, and overall totals. Round each displayed quantity independently from its exact value; never sum rounded values. Support the full `uint64` range (0 through 18446744073709551615 bytes) without overflow or floating-point precision loss; the maximum formats as `16 EiB`. Exact internal total overflow remains an error under 3.4, not a formatting saturation case. With `-b` or `--bytes`, use decimal integer bytes throughout instead, preserving the example's original sizes of 8192, 4096, and 8192 allocated bytes and totals of 16384 logical and 12288 allocated bytes. Separate groups with a blank line. With no groups, print `No duplicate files found.` followed by the totals, allocated-estimate caveat, and completion line. For a partial scan replace `Scan complete.` with `Scan incomplete; results cover successfully validated files only.` A fatal error before a report can be produced requires only a stderr diagnostic.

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

7.6. Zero sizes and totals display as `0 B` by default and `0 bytes` in byte mode. Distinct exact sizes may display the same rounded value; this must not affect duplicate detection. Totals may differ from sums of displayed rounded values. Boundary promotion applies consistently at every unit transition; EiB is the largest supported unit.

## 8. Acceptance criteria

8.1. Equal-content files with different names in nested directories form one group with absolute paths and correct logical and allocated bytes.

8.2. Same-name and same-size fixtures with different full hashes are not grouped together. Large files with matching prefixes but different tails are separated after full hashing.

8.3. Two hard links plus one independent identical file count as two copies, displaying all three paths. Hard links alone produce no group. Repeat across devices to verify inode numbers alone do not establish identity.

8.4. File/directory symlinks and dangling links are skipped, symlink root components are rejected, and replacement-race checks prevent traversal. FIFOs and devices are not read and do not hang scans.

8.5. Under an account lacking access to selected entries, the scan diagnoses failures, continues accessible work, marks results incomplete, and exits 1.

8.6. Verify different allocations within one group, zero-allocation sparse files where supported, external hard links, and deterministic retained-copy selection. The example totals are logical 16384 and allocated 12288 bytes. No underlying file or alias is double-counted.

8.7. Scanning performs no writes to scanned files and preserves contents, names, locations, and hard-link relationships. Filesystem-managed access-time changes do not violate this criterion.

8.8. Empty trees and no-duplicate trees yield zero totals and exit 0. Verify help, version, byte options, `--`, invalid arguments/root paths, and stderr/stdout separation against section 4.

8.9. Build with only standard-library dependencies; run without application network access or external helper programs.

8.10. Verify the hashing stages with files of 0, 16383, 16384, and 16385 bytes: size singletons are not hashed; candidates at or below 16384 bytes are hashed once; larger partial-hash singletons receive no full hash; only surviving larger candidates receive full hashing.

8.11. Detectable mutations and disappearing files are excluded without retries, leaving only validated groups and incomplete status. Verify deterministic ordering, quoted unusual filenames, both presentation modes, and overflow failure behavior.

8.12. Both standalone version aliases produce identical exact output and status 0 without filesystem scanning. Verify `dev` builds and a build injected with `v0.2.0`, including execution without Git available. Verify empty stderr on success and output-writer failure handling. Reject version/help combinations, version with a root or byte options, and repeated version options with syntax status 2.

8.13. Test IEC formatting at zero, one byte, every power-of-1024 transition and its neighbors through EiB, fractional values, rounding ties, trailing-zero removal, rounding-induced promotion, and the maximum `uint64`. Examples: 1023 → `1023 B`; 1024 → `1 KiB`; 1280 → `1.25 KiB`; 1536 → `1.5 KiB`; 1152 → `1.13 KiB`; 1048570 → `1023.99 KiB`; 1048571 → `1 MiB`; 1048576 → `1 MiB`; 18446744073709551615 → `16 EiB`. Use synthetic numbers, not huge filesystem fixtures. Verify independent rounding of exact group/overall totals, including totals that differ from the sum of displayed rounded file values.

8.14. Both byte aliases reproduce v0.1.0 report text for identical validated fixtures, including zero/one bytes, sparse files, hard-link exclusions, empty results, and incomplete scans. Default reports use IEC sizes at every size field. Verify repeated/mixed byte aliases, missing/extra roots, option placement, unknown/combined/value-bearing options, and literal option-like directory names after `--`. Preserve all existing scan safety, output-error, ordering, and overflow tests in both modes where relevant.

## 9. Features excluded from version 0.2.0

9.1. Automatic or interactive deletion, moving, modification, or replacement of duplicates with links.

9.2. Similarity or perceptual matching.

9.3. Application network services, cloud integrations, and third-party dependencies.

9.4. Following symlinks or counting hard-link aliases as independent copies.

9.5. Byte-by-byte verification after hashing; it may become an optional feature later.

9.6. Decimal SI units such as kB, MB, or GB, user-selected units or precision, and locale-dependent number formatting. Automatic IEC units are included under 5.4.

9.7. JSON output, progress displays, multiple roots, filtering flags, mount-boundary options, and configurable retained-copy selection.

9.8. Parallel hashing, persistent caches, filesystem snapshots, mutation retries, privileged access-time suppression, shared-extent analysis, and guaranteed physical-space reclamation.

## 10. Resolved decisions and remaining ambiguities

10.1. **Comparison strategy — user decision:** Size filtering, 16 KiB SHA-256 prefix filtering, and full SHA-256 for surviving larger candidates are mandatory. Small-file hashes are reused. Size plus full hash suffices; byte comparison is excluded. This reduces I/O while explicitly accepting hash collision risk instead of the stronger, more expensive byte-comparison alternative. Full hashing of larger files covers the entire file, including its prefix.

10.2. **Space accounting — user decision and resolved policy:** Report both logical and allocated bytes, including both recoverable estimates. Use Linux `st_blocks * 512` for per-file allocation. Retain the lexicographically first file rather than choosing by allocation: this is stable and easy to explain, though it does not maximize savings. Known external/unobserved hard links exclude a redundant file from both estimates because removing discovered aliases cannot reclaim it; assuming every discovered file is reclaimable would overstate savings. Retention and estimates are hypothetical, never cleanup instructions executed by the tool.

10.3. **Hard-link presentation:** Show every discovered alias, sorted under one underlying file. This gives users complete paths while preventing double-counting; a representative-only display would conceal aliases needed to reclaim space.

10.4. **Report format:** Use deterministic text, quoted paths, stdout reports, and stderr diagnostics. Version 0.2.0 defaults to IEC units; explicit byte mode preserves v0.1.0 report text. Internal accounting remains exact integer bytes. Explicit no-duplicate and incomplete messages distinguish successful empty results from partial scans. JSON remains deferred.

10.5. **CLI contract:** One root, standalone help/version, byte options, and `--` define the CLI contract. Status 0 means successful completion rather than absence of duplicates; statuses 1 and 2 distinguish operational failures from input errors. A grep-style finding-dependent status was considered but would conflate findings with scan success for this reporting utility.

10.6. **Concurrent changes:** Validate metadata and opened identities, skip detected changes, and do not retry. Retrying adds complexity and can loop on active files; snapshots would provide stronger consistency but exceed v0.2.0. Changes that evade metadata checks or occur after validation remain possible. Reports describe observed state, not an atomic filesystem snapshot.

10.7. **Traversal:** Include hidden entries and cross mounts to honor recursive directory scanning without hidden exceptions. Reject root-path symlinks and enforce no-follow opens; resolving the root symlink would weaken the user's prohibition. Skip special files because they are not ordinary stored content and may block or have side effects. Track directory identities to terminate unusual mount cycles. Mounted remote storage is allowed without application networking; restricting to local filesystem types would add surprising scope rules.

10.8. **Empty files:** Include them because their contents are identical; zero savings are still valid. Excluding them would create an undocumented exception to duplicate detection.

10.9. **Compatibility and scale:** Go 1.24+ and Linux amd64/arm64 define the initial target. Sequential streaming keeps memory and I/O behavior simple; metadata is held in memory. Parallelism and disk-backed indexing are deferred until measured needs justify them. No arbitrary performance threshold blocks initial implementation.

10.10. **Read-only semantics:** Prohibit application writes, while allowing normal kernel access-time updates. Requiring suppression could demand privileges or fail on some filesystems; no access-time restoration is attempted because that itself writes metadata.

10.11. **Allocated-space ambiguity and limits:** Dual-size accounting raises questions that generic allocation metadata cannot fully answer: compressed/shared/reflink extents, snapshots, delayed allocation, filesystem metadata overhead, and open file descriptors can change or delay actual reclaimed space. Adopt the explicit nominal estimate in 5.3 and always print the caveat in 5.2. Do not infer unique physical ownership from block counts or promise actual freed bytes. Accurate physical reclamation remains filesystem-dependent and outside v0.2.0; no unresolved allocation policy prevents implementation.

10.12. **Version identity — proposed policy for review:** Use lowercase executable name `dupfind` and preserve the release tag verbatim, including `v`. A package-level string initialized to `dev` is a simple linker injection target (`-X main.version=v0.2.0`). Git is a release-time source only; do not query Git or infer versions from runtime build metadata. This makes source builds without injection predictably identify as development builds.

10.13. **Rounding — proposed policy for review:** Round half up to two decimal places and promote rounded 1024 values, as specified in 5.4. Integer quotient/remainder arithmetic avoids floating-point loss near the upper range. Implementations must also avoid overflowing intermediate multiplication (for example, multiplying a large byte count or remainder by 100). A rounded `16 EiB` for the maximum uint64 is presentation only, not an internally representable byte total.

10.14. **CLI compatibility — proposed policy for review:** Require byte options before the root/separator and accept repeated aliases idempotently; keep help/version strictly standalone. The task does not prescribe repetition or option placement, so these are explicit proposals rather than inherited behavior. Existing valid scan invocations retain their meaning, including literal names after `--`. Default report text intentionally changes; consumers needing v0.1.0 byte text must opt into `--bytes`. No scanning or safety policy changes are proposed. Review these details and 10.12–10.13 before implementing; no further technical ambiguity has been identified.
