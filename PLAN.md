# DupFind v0.1 implementation plan

## Scope and baseline

Implement the approved `SPEC.md` incrementally, using only the Go standard
library on Linux amd64 and arm64 with Go 1.24 or newer. The repository currently
contains project instructions, the specification, and assignments; it has no Go
module or source code. This plan proposes future work only. Each stage requires
its own assignment; this document does not authorize implementation or commits.

The final program is a read-only duplicate reporter. No cleanup, additional CLI
flags, parallel hashing, caches, byte comparison, or other deferred features are
included. There are no identified conflicts between Task 003 and the specification.

## Architecture

### Files and package organization

Use one root-level `package main` initially:

| Proposed file | Responsibility |
| --- | --- |
| `go.mod` | Module declaration and minimum Go version 1.24. |
| `main.go` | Connect process arguments, stdout/stderr, and exit status. |
| `cli.go` | Parse the exact argument grammar and coordinate the pipeline. |
| `model.go` | File identity, metadata, candidate, and report data structures. |
| `fs_linux.go` | Linux metadata extraction, descriptor-relative operations, safe root resolution and reopening. |
| `scan_linux.go` | Sequential directory traversal, alias collection, and cycle detection. |
| `hash.go` | Size filtering, partial hashing, full hashing, and candidate validation. |
| `report.go` | Final grouping, sorting, checked estimates, and text rendering. |
| Corresponding `*_test.go` files | Unit and integration tests next to their implementation. |

Add files when their stage needs them, rather than creating empty scaffolding.
Linux-specific tests use `_linux_test.go`. No public library, `cmd/` hierarchy,
dependency injection framework, or package per pipeline stage is needed for one
small executable. Split into internal packages only if later complexity justifies
it. Choose the module identifier from the repository's canonical location when
establishing the module; no dependency download is needed.

Refer to specific source files by filename throughout implementation discussions.
For example, `fs_linux.go` contains the Linux filesystem access helpers; "helper
file" is descriptive terminology, not a special Go feature, a separate executable,
or an external helper program. The `_linux.go` suffix restricts compilation to
Linux while the file remains in the same `main` package. Tests remain beside the
implementation, for example `fs_linux_test.go` and `hash_test.go`.

### Main data structures

- `fileID`: device and inode together, used as a comparable map key. Inode alone
  is insufficient across mounted filesystems.
- `fileMetadata`: identity, type, logical bytes, allocated bytes, link count,
  and nanosecond modification/change times. Preserve all fields needed for
  consistency checks; validate allocation and size values before conversion.
- `fileRecord`: discovery metadata, all discovered aliases, partial/full SHA-256
  values and their availability, and exclusion state. Keep a safe relative
  component sequence for access separately from the absolute display path.
- `scanResult`: underlying file records and an incomplete flag. Maintain a
  separate visited-directory identity set during traversal.
- Grouping keys: size, then `(size, partialHash)`, then `(size, fullHash)`;
  SHA-256 digests are fixed-size `[32]byte` values suitable for map keys.
- `duplicateGroup` and `report`: sorted file records, retained copy, per-group
  estimates, overall estimates, and scan completion state.

Use validated nonnegative `uint64` byte quantities and checked addition and
multiplication. Negative metadata and overflow are failures, never wrapped
values or implicit zeroes. Store aliases once per discovered path and count
each `(device, inode)` once. If observations of one identity disagree, exclude
that underlying file rather than silently accepting conflicting metadata.

### Functions and data flow

Names below describe intended boundaries, not a requirement to freeze signatures
before implementation:

1. `main` in `main.go` calls `run(args, stdout, stderr)` in `cli.go` and passes
   its result to `os.Exit`. `run` returns normally so deferred resource cleanup
   runs before process exit.
2. `parseArgs` in `cli.go` handles one directory, an optional leading `--`, and
   sole-argument help. Parsing is explicit because the allowed grammar is very
   small.
3. `openRoot` in `fs_linux.go` resolves the supplied path safely and returns a
   root descriptor and an absolute display path. It distinguishes invalid roots
   from inaccessible roots and other operational errors.
4. `scanTree` in `scan_linux.go` recursively enumerates entries, gathers
   metadata, merges aliases by identity, and records recoverable entry errors
   while continuing elsewhere.
5. `groupBySize` in `hash.go` removes identities without a same-size peer.
   `hashCandidates` computes 16,384-byte prefix hashes, removes partial-hash
   singletons, then computes full hashes only for surviving larger files.
   Small-file full hashes reuse the prefix result.
6. `validateCandidates` in `hash.go` checks surviving duplicate candidates and
   every reported alias immediately before report construction. Exclude an
   entire underlying file if its metadata or any reported alias cannot be
   validated; never retry.
7. `buildReport` in `report.go` drops groups reduced to singletons, sorts
   aliases/files/groups, chooses the first file to retain, applies hard-link
   exclusions, and computes checked totals. It completes arithmetic before any
   report is rendered.
8. `writeReport` in `report.go` emits the specified layout to stdout.
   Diagnostics go to stderr. `run` selects status 0, 1, or 2 from parsing, root
   validation, scan completion, arithmetic, and output errors.

Process files sequentially using a reusable bounded buffer. For a full hash of a
large file, read from offset zero, including the prefix again. Metadata grows
with the number of files and paths; file contents do not accumulate in memory.
Do not retain a descriptor for every file. Close file descriptors after each
operation and directory descriptors as traversal unwinds; account for resource
exhaustion as an operational error.

### Filesystem safety and consistency

Centralize filesystem access in `fs_linux.go`, the Linux filesystem helper file.
Traversal in `scan_linux.go` decides which entries to visit; `fs_linux.go` supplies
safe root and child opens, metadata extraction, and metadata comparison helpers.
The hashing and candidate-validation code in `hash.go` uses those same helpers
when reopening files and checking identities and metadata.

Walk root components from an anchored directory descriptor, checking each
component before processing a following `..`; lexical cleaning must never erase a symlink component such as
`link/..`. For relative input, anchor to the working directory. Construct the
absolute report path only after successful component validation.

Use standard-library Linux descriptor-relative/no-follow operations for actual
opens, not just a preliminary `Lstat` followed by an ordinary path open. Verify
the available standard-library syscall surface on both target architectures in
Stage 3. Prefer shared wrappers; if an operation needs architecture-specific
plumbing, isolate the smallest necessary implementation in architecture-tagged
files. No third-party syscall package or external helper is permitted.

Directory opens must require directories and prohibit symlink following. Inspect
entries without following links; skip observed symlinks and special files. File
opens must prohibit following links and avoid blocking on a replacement FIFO,
then verify the opened descriptor describes the expected regular file before
reading. A safe metadata-descriptor approach can avoid opening special objects
for content access. Reopening a candidate must walk its parent components safely
and compare expected directory identities, not resolve an unchecked absolute
pathname. Record directory identities needed to detect replacements and cycles.

Compare discovery metadata against descriptor metadata before and after each
hashing stage and again before reporting, including identity, type, size,
nanosecond mtime/ctime, link count, and allocation. Revalidate every reported
alias through safe access. Detected replacement, mutation, or disappearance
excludes the underlying file, marks the scan incomplete, and produces a
diagnostic without retry. This is best-effort consistency, not a snapshot.
Ordinary kernel-managed access-time changes are allowed; never restore metadata.

### Reporting and error handling

Use ordinary returned errors with operation/path context. A small diagnostic
helper quotes paths with `strconv.Quote`, including paths inside wrapped
filesystem errors; avoid printing an unescaped `os.PathError` that could inject
newlines. Helpers return errors rather than calling `os.Exit` or terminating the
whole scan. Keep incomplete state explicit instead of inferring it from text.

- Invalid CLI syntax or missing, non-directory, or symlink-containing roots:
  status 2. Syntax errors also print usage to stderr.
- Existing inaccessible roots, fatal I/O errors, output errors, and numeric
  overflow: status 1. Failure before report construction needs only a diagnostic.
- Entry metadata, directory-read, open, read, and validation failures: diagnose,
  continue where possible, and produce an incomplete report with status 1.
- An unchanged accessible scan, including no duplicates: status 0. Help prints
  usage to stdout and returns 0.

Handle stdout write failures explicitly; do not claim a successfully emitted
report after a failed write. A stderr failure still yields failure status, even
when no further diagnostic can be delivered.

Sort by raw path bytes, not locale. Label the first sorted underlying file as
retained, and label additional aliases `Hard link:`. Label files whose observed
link count exceeds discovered aliases as specified, including a retained file
with that condition. Count a redundant file's logical and allocated bytes only
when its link count equals its discovered alias count. Allocation is always
`st_blocks * 512`, never filesystem block size. An impossible link count below
the discovered alias count indicates invalid/inconsistent observations and must
not yield confirmed estimates.

### Significant choices and alternatives

- One package with separate files keeps boundaries readable without unnecessary
  exported APIs. Multiple packages would add coordination overhead at this size.
- Explicit argument parsing makes the sole-help and `--` rules easy to test;
  a generalized flag layer offers little value for this CLI.
- Descriptor-relative access is more involved than `filepath.WalkDir` plus
  pathname opens, but pathname checks alone cannot meet replacement-race safety.
- Sorting after collection makes output and retention independent of traversal
  and map iteration order. Streaming the final report during discovery cannot
  reliably establish complete groups or estimates.
- Sequential streaming favors predictable resources and understandable control
  flow. Concurrency and persistent indexing are outside the approved scope.
- Tests use narrow internal seams for controlled I/O failures and mutations;
  avoid a generic virtual filesystem. Real temporary-directory integration tests
  still verify the Linux access behavior.

### Code documentation policy

Write thorough, human-readable documentation alongside implementation, supporting
both maintenance and the project's Go/Computer Science learning objectives.
Explain purpose, contracts, and non-obvious decisions; avoid restating obvious
code or turning every function into a tutorial. Keep comments close to the code
and update them whenever behavior changes.

Use Go documentation comments directly before the declarations they describe.
Place the command's package overview before `package main` in `main.go`; describe
DupFind's purpose, read-only behavior, and pipeline at a high level. Document
exported declarations and important unexported types, functions, methods,
constants, variables, and fields. Begin declaration comments with the declared
name where appropriate, use complete sentences, and follow Go doc-comment
formatting for paragraphs, lists, and examples. Do not export internal APIs merely
to make their documentation visible.

Document significant inputs, results, errors, side effects, assumptions, and
invariants. In particular:

- `model.go`: Explain identity keys, byte units, alias ownership, metadata
  validity, and candidate/hash state invariants.
- `fs_linux.go`: State descriptor ownership and who closes each descriptor,
  no-follow protections, expected identities, metadata comparisons, and behavior
  on changes or failures. Explain descriptor-relative access and the race it
  addresses near the relevant operations.
- `scan_linux.go`: Explain alias merging, visited-directory identities,
  traversal resource lifetimes, and how recoverable errors affect completion.
- `hash.go`: Explain staged filtering, small-file hash reuse, full hashing from
  offset zero, bounded reads, and exclusion without retries. State the accepted
  hash-collision risk and best-effort consistency limits: validation is not a
  filesystem snapshot and cannot detect every possible concurrent change.
- `report.go`: Explain deterministic retention, external-link exclusions,
  checked arithmetic, and why allocation uses `st_blocks * 512`. Distinguish
  logical bytes, allocated bytes, and nominal estimates from actual freed space.
- `cli.go` and `main.go`: Explain argument and exit-status contracts, stream
  ownership, and why process exit happens only after `run` returns.
- Corresponding `*_test.go` files: Explain unusual fixtures, controlled mutation
  or race simulations, and capability-dependent skips when intent is not clear
  from test names and code.

Declaration comments provide the browsable reference; inline comments explain
local decisions and safety reasoning. Both must remain accurate, but inline
comments are not automatically included in the normal documentation listing.

After the module and relevant source exist, run these standard Go tool commands
from the project root to review documentation:

- `go doc`: Read the command's package overview.
- `go doc -cmd -u -all`: Render declaration documentation as text, treating
  `package main` as a regular package (`-cmd`), including unexported declarations
  (`-u`), and expanding the documentation (`-all`). Its stdout can be saved as a
  generated text reference when needed; no generated copy needs to be committed.
- `go doc -u -src openRoot`: Inspect a specific helper's documentation and source,
  including inline safety comments, once `openRoot` exists. Substitute another
  declaration name when reviewing other functionality.

These commands use Go's own tooling and need no documentation framework or
third-party dependencies. Do not generate documentation before source exists.
Review rendered output and source comments for clarity and correctness; successful
tool execution, `gofmt`, and `go vet` do not establish documentation completeness.

## Incremental implementation stages

Every stage is sized for a separate commit, but staging and committing require
explicit user authorization. Each stage must preserve existing changes, run
`gofmt` on Go edits, run its tests and the existing suite, and run `go vet ./...`.
Each stage also requires documentation for its new or changed declarations and
non-obvious behavior, following the policy above. Review source comments against
the implementation and tests, then inspect the available documentation with
`go doc -cmd -u -all`. This is a completion criterion for every stage, not work
deferred until the final stage.
Intermediate executables are developmental and must not imply a complete scan
before scanning is implemented.

### Stage 1 — Go module and minimal executable

- **Objective:** Establish `go.mod`, `main.go`, and a small testable entry point.
  Build and run an executable that supports sole-argument help. For other input,
  return an explicit development-only failure until the CLI and scan are wired.
- **Requirements:** SPEC 3.1–3.3 and the help portion of 4.3; partial scaffold,
  not v0.1 acceptance.
- **Verification:** `go test ./...`, `go vet ./...`, and `go build` to a temporary
  output directory. Smoke-test help output/status and ensure ordinary input does
  not falsely claim a completed scan. No dependencies or network service needed.
- **Concepts:** Modules, packages, `main`, functions, return values, `io.Writer`,
  basic tests, and process exit status.

### Stage 2 — Exact command-line parsing

- **Objective:** Add the complete argument grammar, usage text, stdout/stderr
  separation, and `run` orchestration boundary. Defer filesystem validation to
  Stage 3; valid directory arguments still receive the development-only failure.
- **Requirements:** SPEC 4.1–4.4 and CLI portions of 8.8.
- **Verification:** Table-driven tests for no arguments, extra arguments, unknown
  flags, sole `-h`/`--help`, help mixed with other arguments, `--`, hyphen-leading
  directories after `--`, and ordinary relative/absolute paths. Verify usage and
  diagnostics on the correct stream and syntax status 2.
- **Concepts:** Slices, table-driven tests, small parsers, and separation of
  process wiring from testable application logic.

### Stage 3 — Safe Linux access and metadata primitives

- **Objective:** Implement root resolution, descriptor ownership, safe child and
  file opens, metadata decoding/comparison, and checked byte arithmetic. Confirm
  standard-library support on amd64 and arm64 before building traversal on it.
- **Requirements:** SPEC 2.6–2.8, 3.3–3.4, 4.2, root portions of 4.4/6.1,
  6.4–6.5, 7.4, and 10.10.
- **Verification:** Temporary-tree tests for missing/non-directory roots,
  inaccessible roots under an unprivileged account, relative/absolute paths,
  intermediate/root symlinks, dangling links, `link/..`, and trailing components.
  Controlled replacements must reject symlinks and FIFOs without hanging.
  Test metadata comparisons field by field, invalid allocation, conversion and
  overflow boundaries. Cross-compile both targets; compilation alone is not a
  substitute for runtime safety tests on each architecture.
- **Concepts:** File descriptors, `defer`, Linux device/inode identity, no-follow
  access, time-of-check/time-of-use races, build constraints, and integer overflow.

### Stage 4 — Discovery and hard-link identity collection

- **Objective:** Walk safely and sequentially; collect regular files, absolute
  aliases and metadata, merge hard links, track directory identities, and
  continue through accessible portions after failures. Verify discovery through
  internal tests; do not yet present discovery as completed duplicate detection.
- **Requirements:** SPEC 2.1, 2.7–2.9, 3.4, 6.2, 6.5, 7.3–7.5, and discovery
  portions of 8.1/8.3–8.5.
- **Verification:** Nested and hidden files, empty trees, hard links, ordinary
  and dangling symlinks, symlink cycles, FIFOs and Unix sockets. Inject directory
  read/metadata errors and repeated directory identities. Verify incomplete
  state and continued traversal. Test identical inode numbers on different
  devices with synthetic metadata; reserve real multi-device coverage for the
  final environment-dependent suite. Ensure aliases are not duplicated.
- **Concepts:** Recursion, maps and sets, comparable struct keys, graph cycle
  detection, and recoverable versus fatal errors.

### Stage 5 — Staged hashing and validated duplicate groups

- **Objective:** Implement the exact size → prefix → full-hash pipeline,
  bounded reads, small-file hash reuse, metadata checks around each hashing
  stage, and final candidate/alias validation. Remove failed identities and
  recompute groups without retrying.
- **Requirements:** SPEC 2.2–2.3, 3.4, 6.3–6.5, 7.1–7.3, 7.5, 8.1–8.2,
  8.10–8.11, and 10.1/10.6.
- **Verification:** Distinct copies with differing names; hard-links-only input;
  equal sizes with unequal bytes; matching large prefixes with different tails;
  and sizes 0, 16383, 16384, 16385. Instrument stage calls/bytes read to prove
  singletons are filtered, small files hash once, and only surviving large files
  receive full hashing from offset zero. Inject read errors and mutations before,
  during, and after hashing and before reporting. Test disappearing aliases,
  replacement identities and groups reduced to one. All confirmed files must
  pass required checks; failed files contribute neither groups nor totals.
- **Concepts:** SHA-256, streaming I/O, composite map keys, progressive filtering,
  hash collision assumptions, and consistency without filesystem snapshots.

### Stage 6 — Estimates, deterministic report, and complete CLI wiring

- **Objective:** Implement sorted groups/aliases, retained-copy selection,
  external-link labels, checked per-group/overall estimates, exact text layout,
  and final exit-status selection. Remove developmental failure placeholders.
- **Requirements:** SPEC 2.4–2.5, 3.4, 4.4, 5.1–5.4, 6.1–6.3, 7.1/7.5,
  8.6/8.8/8.11, and 10.2–10.5/10.11.
- **Verification:** Golden output tests for the specified example (logical 16384,
  allocated 12288), hard-link aliases, external links, zero-length duplicates,
  no duplicates, and incomplete scans. Use synthetic metadata for exact differing
  allocations and overflow cases. Shuffle input order to prove deterministic
  retention and output. Exercise unusual filenames, including newline, quote,
  backslash and non-UTF-8 bytes; ensure diagnostics quote paths too. Check every
  output byte unit and status, fatal overflow before report emission, and failing
  output writers. Integration tests exercise `run` against temporary trees.
- **Concepts:** Stable ordering, pure report construction, golden tests, checked
  accumulation, and the distinction between logical size and allocation.

### Stage 7 — End-to-end acceptance and compatibility verification

- **Objective:** Close coverage gaps and verify the assembled executable against
  all acceptance criteria, without adding features or changing requirements.
- **Requirements:** SPEC 8.1–8.11, read-only operation in 2.6/10.10, and platform,
  dependency, resource, and network constraints in 3.1–3.4.
- **Verification:** Run the full suite and `go vet ./...`; build for Linux amd64
  and arm64 and execute on each available target. Run subprocess tests for real
  exit codes and stream separation, with timeouts for FIFO/replacement tests.
  Run permission fixtures under an unprivileged account. Verify sparse-file
  logical contents and observed allocation where supported, external hard links,
  cross-device identity, and available mount-boundary fixtures. Repeated scans
  of unchanged fixtures must match. Compare fixture contents, names, locations,
  modes, and hard-link relationships before/after; do not require unchanged atime.
  Inspect dependencies to confirm standard-library-only builds and inspect
  application code for networking or external process invocation. Where the test
  environment supports it, run the built program with network access disabled.
- **Concepts:** Unit versus integration testing, platform compatibility,
  capability-dependent tests, invariants, and limits of evidence from tests.

## Test discipline and completion criteria

Use `testing`, `t.TempDir`, synthetic data and standard-library helpers only.
All fixture writes, hard-link creation, replacement races, and permission changes
stay inside designated temporary test directories. An external hard-link fixture
means a sibling outside the scan root but still inside the test directory.
Never use personal files, mount filesystems, create privileged devices, or require
elevated privileges to run ordinary tests.

Tests depending on filesystem capabilities or environment permissions must report
explicit skips and their reasons. Root-run permission tests cannot establish the
unprivileged-access criterion. For actual multi-device tests, use only explicitly
designated disposable test roots on each device; otherwise record the gap and
retain synthetic identity coverage. A device-entry integration fixture may use an
already provisioned disposable environment, but ordinary tests must not create
privileged devices. Sparse allocation tests check observed metadata, not a
portable assumption that all filesystems allocate the same number of blocks.

Prefer deterministic mutation hooks at access/hash boundaries to timing sleeps;
pair them with real descriptor-relative integration tests. Tests may launch the
built executable using the standard library, but the application itself must not
launch helper processes. Test binaries and build outputs belong in temporary
directories. Run `go test ./...` for the whole suite and `go vet ./...` for static
checks after each stage; broaden checks when failures or new risks justify it.

At the end of each assigned stage, report files changed, behavior implemented,
commands run and results, skipped or outstanding checks, and concepts introduced.
Include documentation added or updated and the results of its review. Introduce
Go doc comments and `go doc` in Stage 1, then explain relevant contracts and
decisions alongside the concepts introduced in each subsequent stage.
Do not claim full v0.1 acceptance until all SPEC 8 criteria are verified or any
remaining environment limitations are explicitly identified. No stage authorizes
staging files, committing, switching branches, or pushing.
