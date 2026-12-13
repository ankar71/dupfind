# DupFind v0.1 acceptance record

The complete duplicate-reporting pipeline is implemented. No cleanup is performed.
This record documents verification evidence and environment limits; SPEC.md remains
the product source of truth.

## Running and building

On Linux with Go 1.24 or newer:

```sh
go build -o /tmp/dupfind .
/tmp/dupfind --help
/tmp/dupfind -- /path/to/disposable-test-tree
```

The command returns 0 for complete scans (including duplicate findings), 1 for
incomplete scans or operational failures, and 2 for invalid syntax or roots.
Reports go to stdout; quoted diagnostics go to stderr. Scans are read-only apart
from ordinary filesystem-managed atime updates. Recoverable byte counts are nominal
estimates; hard links outside the discovered tree can exclude a file from them.

## Verification performed

The verification host is Linux amd64, uid 1000, running
`go1.27.5-X:nodwarf5`. Permission fixtures ran without root privileges.

- `go test -count=1 -v ./...`: passed, with the three capability skips below.
- `go vet ./...`: passed.
- `gofmt` and `git diff --check`: clean.
- `go doc -cmd -u -all`: generated and reviewed; declaration comments describe
  ownership, consistency checks, error propagation, and byte accounting.
- Linux amd64 and arm64 executable and test-binary builds with `CGO_ENABLED=0`:
  passed. The amd64 executable and subprocess tests ran successfully.
- `go list -deps` with the `Standard` field: the only non-standard package is the
  local `dupfind` package. `go list -m all` lists only the local module.
- Application-source inspection: no network imports/calls or external process
  invocation. The application uses sequential discovery/hashing, a bounded hashing
  buffer, and bounded directory batches; metadata grows with discovered paths.
- A built executable scanned duplicate fixtures in a new network namespace with
  no external network interfaces. User/network namespaces required no elevated
  privileges. Namespace creation is capability-dependent on other hosts.

Build outputs and generated documentation were kept outside the repository in
`/tmp`. Test fixture changes are confined to temporary directories. The optional
second-device test writes only beneath an explicitly designated disposable root.
The Unix socket fixture needed execution outside the tool sandbox, which denied
`setsockopt`; the approved run passed as uid 1000.

## Acceptance coverage

| SPEC criterion | Evidence |
| --- | --- |
| 8.1: nested, differently named copies | Hash boundary tests, CLI golden integration, executable acceptance |
| 8.2: differing contents and matching large prefixes | Hash filtering tests and executable large-prefix fixtures |
| 8.3: hard links and device/inode identity | Discovery identity tests, hard-links-only and alias-report tests; real second-device check skipped |
| 8.4: symlinks, special files, replacement safety | Root/no-follow tests, FIFO and Unix socket subprocess fixtures, timed replacement tests; device-node runtime fixture unavailable |
| 8.5: access failures | Unprivileged root, unreadable-file, directory, and real executable status/stream tests |
| 8.6: allocation, external links, retention | Exact synthetic report example, real external links, sparse allocation, shuffled ordering |
| 8.7: no writes to scanned files | Repeated executable scans compare names, locations, contents, modes, identities, link counts, allocation, mtime and ctime; atime excluded |
| 8.8: empty/unique results and CLI | CLI grammar and integration tests; executable help, error codes, root failures and stream separation |
| 8.9: standard library and no networking/helpers | Dependency/source inspection, static builds, network-isolated execution |
| 8.10: exact staged hashing | Instrumented byte-count and digest tests at 0, 16383, 16384, 16385 bytes; prefix singletons and full-tail differences |
| 8.11: mutation, escaping, ordering, overflow | Controlled read/mutation/alias tests, isolated and joined read-error regression, shuffled reports, checked group/overall totals, output-writer failures |

Sparse-file verification observed 1,048,576 logical bytes, zero allocated bytes
for the sparse copy, and 1,048,576 allocated bytes for the dense copy. They formed
one duplicate group with savings based on the redundant copy's observed allocation.
These values describe this filesystem, not a portable allocation assumption.

## Skipped and outstanding environment checks

- `TestMultiDeviceAcceptance`: no explicitly designated disposable second-device
  root. Synthetic tests verify equal inode numbers on different devices remain
  distinct. Set `DUPFIND_TEST_SECOND_DEVICE_ROOT` only to an authorized disposable
  directory on a second device to enable the real identity test.
- `TestMountBoundaryAcceptance`: no provisioned disposable mounted fixture. Tests
  do not create mounts; source inspection confirms no device-boundary filtering.
- `TestDeviceEntryAcceptance`: no provisioned disposable device-node fixture.
  Ordinary tests do not create privileged devices; FIFO/socket coverage and type
  filtering are verified separately.
- Linux arm64 runtime safety tests remain unexecuted: the host rejects the arm64
  executable with `Exec format error`. Cross-compilation does not establish runtime
  correctness on that architecture.
- The minimum Go 1.24 toolchain was not separately verified; the module declares
  Go 1.24 and verification used the newer host toolchain.

Functional verification passes on this Linux amd64 environment. Full platform and
filesystem acceptance remains qualified by the explicit limits above. No release
has been published. Validation is best-effort, never a filesystem snapshot, and
allocated-byte estimates do not guarantee physical space reclamation.
