# DupFind v0.1 specification

## 1. Project overview

1.1. DupFind is a standalone Linux command-line utility written in Go that identifies duplicate files within a supplied directory tree.
1.2. Version 0.1 reports duplicates and potentially recoverable space; it does not perform cleanup.

## 2. Functional requirements

2.1. Accept a directory as a command-line argument and recursively scan its subdirectories.
2.2. Identify files with identical contents regardless of filename or location within the scanned tree. Equal sizes or filenames alone do not establish duplication.
2.3. Group duplicates by content. Each reported group must contain at least two distinct underlying files.
2.4. Report full absolute paths and file sizes for the duplicate files. Whether every hard-link alias is displayed remains open (10.3).
2.5. Calculate potentially recoverable space by counting only redundant copies, retaining one distinct underlying file per group. The size metric and reclaimability assumptions remain open (10.2).
2.6. Never modify, move, or delete scanned files.
2.7. Do not follow symbolic links to files or directories.
2.8. Treat hard links to the same underlying file as one copy for duplicate detection and space accounting. Underlying-file identity must distinguish files on different devices.
2.9. Handle inaccessible entries gracefully and continue scanning accessible portions of the tree where possible.

## 3. Non-functional requirements

3.1. Use only the Go standard library; require no third-party libraries or external helper programs at runtime.
3.2. Operate entirely offline, without network services or network requests by the application.
3.3. Provide a standalone executable for Linux. Supported Go versions, Linux versions, and architectures remain open (10.9).
3.4. Preserve correctness independently of filenames and traversal order. Performance targets and resource limits remain open (10.9).

## 4. Command-line interface

4.1. The required invocation is `dupfind <directory>`.
4.2. The directory argument selects the root of the recursive scan; reported paths must be absolute even when the argument is relative.
4.3. Missing or invalid arguments must produce a clear diagnostic. Optional flags, help/version behavior, extra-argument handling, and exit codes remain open (10.5).

## 5. Expected output with an example

5.1. Output must make group membership, paths, file sizes, and potentially recoverable space clear.
5.2. The following illustrates required information, not a finalized output format. Assume four distinct underlying files, no hard-link aliases, and logical-byte accounting with one copy retained per group:

```text
Duplicate group 1 — 2 copies, 4096 bytes each
  /data/photos/original.jpg
  /data/backup/renamed.jpg
  Potentially recoverable: 4096 bytes

Duplicate group 2 — 2 copies, 1024 bytes each
  /data/notes.txt
  /data/archive/notes-copy.txt
  Potentially recoverable: 1024 bytes

Total potentially recoverable: 5120 bytes
```

5.3. Under the illustrative logical-byte model, a group with `n` distinct underlying files of size `s` contributes `(n - 1) * s`; total space is the sum across groups. This model is pending resolution of 10.2.
5.4. Output ordering, size units, escaping of unusual filenames, no-duplicate output, and output streams remain open (10.4).

## 6. Error handling

6.1. Report an inaccessible root directory or an argument that is not a directory with a clear diagnostic.
6.2. Report inaccessible files and subdirectories without crashing; continue processing other accessible entries where possible.
6.3. Do not claim that unreadable or incompletely compared files are confirmed duplicates. Indicate when errors make the scan incomplete.
6.4. Handling of files that disappear or change during scanning, including retries and result validity, remains open (10.6).
6.5. Exact diagnostic format and the distinction between fatal errors and partial-success exit statuses remain open (10.5).

## 7. Edge cases

7.1. Empty directory trees and trees containing no duplicates must complete without reporting duplicate groups.
7.2. Different filenames with identical contents belong together; identical filenames with different contents do not. Same-size files with different contents must not be grouped together.
7.3. Multiple hard-link paths to one underlying file alone must not form a duplicate group or increase the recoverable-space estimate.
7.4. Symbolic links, including dangling links and directory cycles, must not be followed. Root-path symlink handling remains open (10.7).
7.5. Empty files, sparse files, special files, mount boundaries, unusual filenames, and concurrently changing files require explicit policies as recorded in section 10.

## 8. Acceptance criteria

8.1. Given equal-content files in different nested directories with different names, a scan reports them in the same group with correct absolute paths and sizes (2.1–2.4).
8.2. Given same-name or same-size files with different contents, a scan does not group them as duplicates (2.2).
8.3. Given two hard links to one file and an independent identical copy, a scan counts two distinct copies, not three. Hard links alone yield no duplicate group (2.8).
8.4. Given file symlinks, directory symlinks, dangling symlinks, and symlink cycles beneath the root, a scan does not follow them (2.7).
8.5. Given inaccessible entries under an otherwise accessible root, a scan reports errors, processes remaining accessible entries, and indicates incomplete results. Run this check under an account that actually lacks access (2.9, 6.2–6.3).
8.6. Given known duplicate groups, the recoverable-space total counts each distinct redundant copy once and matches the metric selected in 10.2. Under the illustrative logical model, the example in section 5 totals 5120 bytes (2.5).
8.7. Scanning leaves file contents, names, locations, and hard-link relationships unchanged and performs no writes to scanned files (2.6). Access-time semantics remain open (10.10).
8.8. Empty trees and trees without duplicates produce no duplicate groups; invalid root arguments produce diagnostics (6.1, 7.1).
8.9. The executable runs without application network access or external runtime helpers, and its dependencies are limited to the Go standard library (3.1–3.2).
8.10. Tests for unresolved policies must use the decisions recorded in section 10 once approved; this specification does not silently select those policies.

## 9. Features excluded from version 0.1

9.1. Automatic or interactive deletion, moving, modification, or replacement of duplicates with links.
9.2. Detection of merely similar content, including perceptually similar images or text.
9.3. Network services, cloud integrations, and third-party dependencies.
9.4. Following symbolic links or counting hard-link aliases as independent copies.

## 10. Open questions and design decisions

10.1. **Comparison strategy:** Which size filtering, hashing, and final comparison approach should establish content equality? Is byte-for-byte verification required after hash matches? Hash collisions must not silently redefine identical contents.
10.2. **Space accounting:** Does “disk space” mean logical file bytes or allocated filesystem blocks? How should sparse files, compression, shared extents, and hard links outside the scanned tree affect estimates? An estimate must not imply guaranteed reclaimed physical space. If allocated sizes differ, which retained copy determines savings?
10.3. **Hard-link presentation:** Show every alias or one representative absolute path per underlying file? If one, how is it selected?
10.4. **Report format:** What text layout, ordering, units, totals, path escaping, stdout/stderr separation, and no-duplicate message are desired? Is machine-readable output in scope?
10.5. **CLI contract:** Which flags, help/version options, argument-count rules, and exit codes are required? Should finding duplicates affect exit status? How should partial scans be distinguished from complete scans?
10.6. **Concurrent changes:** Skip, retry, or fail when files change or disappear during scanning? What consistency guarantee is expected without a filesystem snapshot?
10.7. **Traversal scope:** Should a root argument that is itself a symlink, or contains a symlink path component, be rejected? Should scanning cross mount points? How should special files such as devices, sockets, and FIFOs be handled safely?
10.8. **Empty files:** Should zero-length files be reported as duplicate groups even when their logical recoverable size is zero?
10.9. **Compatibility and scale:** Which Go/Linux versions and architectures are supported? What file counts, file sizes, memory limits, concurrency limits, and performance targets apply?
10.10. **Read-only semantics:** Does the prohibition on modifying files also require preventing filesystem-managed access-time updates caused by reads, or does it prohibit application writes only?
