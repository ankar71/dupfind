# DupFind v0.2.0 implementation plan

## Scope and baseline

This plan accompanies the proposed v0.2.0 specification prepared by task 005.
It describes future assignments; it does not authorize implementation, branch
changes, staging, commits, tags, pushes, or releases. Review SPEC 10.12–10.14
before implementing their proposed policies. Each stage needs an explicit assignment.

The v0.1.0 duplicate-reporting pipeline already exists in one root `package main`.
`cli.go` parses arguments and coordinates scanning; `main.go` connects process
streams and exit status. `model.go` stores uint64 byte quantities and checked
arithmetic. `fs_linux.go`, `scan_linux.go`, and `hash.go` implement safe discovery,
hard-link identity, staged SHA-256 filtering, and validation. `report.go` separates
checked report construction from rendering. Tests accompany these files, with
subprocess and environment-dependent coverage in `acceptance_linux_test.go`.

Preserve that architecture and all scanning, safety, ordering, estimate, and error
contracts. Scope is standalone version reporting, default IEC presentation, exact
byte options, and accompanying documentation/release preparation. Use only the Go
standard library; keep Linux amd64/arm64 and Go 1.24+ support. No new packages,
parallelism, cleanup, dependencies, or generalized flag framework are needed.

The existing ACCEPTANCE.md records v0.1 evidence, not v0.2 verification. Its arm64
runtime, minimum-toolchain, second-device, mount-boundary, and device-node limits
remain outstanding unless new evidence closes them.

## Design and implementation boundaries

- Extend explicit parsing in `cli.go` with a small result struct carrying an
  action (scan/help/version), the unchanged directory string, and byte mode.
  This is clearer than adding more positional return values or boolean pairs
  that can represent contradictory actions. Handle standalone actions before
  opening any root; retain diagnostic quoting and output-failure propagation.
- Add `version.go` with a documented package-level string `version = "dev"`.
  Release builds can inject `-X main.version=v0.2.0`; it must be a variable, not
  a constant, for linker injection. Do not query Git at runtime. Keep process
  wiring in `main.go` small.
- Add one pure size-formatting helper in `size.go`, with `size_test.go`. Keep
  byte mode simple and exact. For IEC mode select a unit, compute integer and
  fractional parts, round half up, trim zeros, and promote at rounded boundaries.
  Use integer arithmetic over the entire uint64 range. Do not multiply the
  original count or a potentially large remainder by 100 in uint64. One small
  approach is `math/bits.Mul64` and `bits.Div64` for the fractional scaling;
  document the division precondition and use remainder comparison for rounding.
  A carefully proven quotient/remainder alternative is also acceptable. Avoid
  float64 conversion and unnecessarily broad arbitrary-precision abstractions.
- Pass the selected presentation mode explicitly to `writeReport`; keep
  `buildReport`, file metadata, grouping keys, and checked totals in exact bytes.
  Every logical/allocated field uses the same helper. Formatting independently
  computed totals preserves accounting even if rounded displays do not sum.
- Keep existing byte golden outputs as compatibility evidence by explicitly
  selecting byte mode. Add default-mode expectations rather than simply
  replacing every old expectation and losing the compatibility checks.

## Incremental stages

### Stage 1 — Standalone version reporting

**Scope:** `cli.go`, `cli_test.go`, new `version.go`, relevant integration and
subprocess tests. Implement SPEC 4.3–4.5 and 8.12. Introduce the small parsing
result without adding byte flags until their stage. Extend usage for version.

**Verification:** Both aliases must emit exactly `dupfind dev\n`, empty stderr,
and status 0. Reject mixed/repeated version arguments, version with a root,
help/version combinations, and unknown options. Preserve `-- --version` as a
literal directory. Prove the version action returns before the scan path, test
writer failures, and run a linker-injected executable expecting `dupfind v0.2.0\n`.
Run it with Git unavailable (a controlled empty PATH is sufficient for the built
binary). Do not require Git to test ordinary version reporting.

**Concepts:** Link-time string injection, action-based parsing, early returns,
stream contracts, and development versus release identity.

### Stage 2 — Pure IEC formatter

**Scope:** New `size.go` and `size_test.go`; implement SPEC 5.4, 7.6, and the
numeric portion of 8.13. This intermediate stage adds a tested helper; connecting
default output and byte options belongs together in Stage 3.

**Verification:** Table-driven tests for all seven units, zero/one bytes, exact
powers and their neighbors, fractional zeros, exact rounding ties, promotion
thresholds at every applicable boundary, and MaxUint64. Assert the exact examples
in SPEC 8.13. Confirm no intermediate overflow; synthetic uint64 inputs avoid
allocating enormous files. Test exact byte mode, including the legacy `1 bytes`.

**Concepts:** Binary units, fixed-point rounding, quotient/remainder arithmetic,
integer overflow, and why rounded display values are not accounting values.

### Stage 3 — Byte options and default human-readable reports

**Scope:** `cli.go`, `report.go`, their unit/integration tests, and affected
subprocess assertions. Implement SPEC 4.1/4.6, 5.2/5.4, 7.6, and 8.14. Wire byte
mode and change the default in the same stage so compatibility remains available.
Update usage to describe both modes and standalone help/version.

**Verification:** Cover both byte aliases, repeated/mixed aliases, options before
the root, rejected options after it, missing/extra roots, `--`, and literal names
such as `-b`, `--help`, and `--version`. Reject combined or value-bearing flags and
byte options combined with help/version. Run golden reports in both modes for
SPEC 5.2, zero-length duplicates, no duplicates, aliases, external-link exclusions,
differing allocations, sparse fixtures, and incomplete scans. Check every size
field, independently rounded totals, unchanged paths/order/labels, write failures,
and fatal checked-total overflow. A useful rounding fixture has two redundant
1530-byte files: each displays `1.49 KiB`, but their exact 3060-byte total displays
`2.99 KiB`, rather than the sum of the displayed values (`2.98 KiB`). Preserve underlying exact totals
in assertions as well as output strings.

**Concepts:** Presentation versus domain data, explicit configuration flow, golden
compatibility tests, and intentional changes to default output.

### Stage 4 — Documentation, release preparation, and acceptance

**Scope:** Implement the README and release-task changes below after features pass.
Update ACCEPTANCE.md with actual v0.2 evidence, preserving historical context and
explicit environment limits. Reconcile SPEC and CHANGELOG with approved decisions
and completed behavior. This stage prepares instructions, not a release.

**Verification:** Run the full suite and vet, build Linux amd64 and arm64 with CGO
disabled, and execute on each available target. Cross-compilation alone is not
runtime verification. Verify source builds report `dev` and tag-injected builds
report the exact expected tag for both aliases. Test default and byte-mode reports
through the real executable. Confirm standard-library-only dependencies and no
runtime Git/helper invocation. Review documented examples against actual output;
record skipped and unavailable checks honestly. Retain all v0.1 safety coverage.

**Concepts:** Release provenance, reproducible build inputs, compatibility checks,
and distinguishing build evidence from runtime/platform acceptance.

## Required later documentation changes

### README.md

- Update functionality and basic usage for default IEC sizes, `-b`/`--bytes`, and
  standalone `-v`/`--version`; include byte-mode and hyphen-directory examples.
- Convert the report example to SPEC 5.2 and explain powers of 1024, two-decimal
  rounding/promotion, and why displayed values can differ from sums of rounded
  components. Explain that byte mode preserves the v0.1.0 report text.
- Keep logical/allocated accounting and the physical-reclamation caveat; formatting
  changes neither allocation measurement nor hard-link exclusions.
- Describe `dev` source builds, tag-injected release builds, and status 0 for
  version reporting. Refresh version references, links to CHANGELOG, and acceptance
  evidence only when validated. Do not claim unavailable platform checks passed.

### tasks/prepare-release.md

The existing workflow tests the exact tag in isolation, builds a stripped,
CGO-disabled amd64 artifact with `-trimpath`, and creates a draft only. Preserve
those controls and its authorization requirements. Later changes must:

- Take the version from the requested, verified release Git tag, preserving its
  spelling. Pass it to the build using `-ldflags "-s -w -X main.version=TAG"`,
  replacing TAG with the validated tag through correctly quoted shell arguments.
  Build the isolated tagged source, never an unrelated working tree revision.
- Verify both version aliases on the resulting executable against exactly
  `dupfind TAG` plus newline, with status 0 and no stderr; also check help and
  default/byte smoke reports using disposable fixtures.
- Check version reporting without Git available. Fail preparation on missing or
  incorrect injection rather than silently packaging a `dev` binary.
- Preserve archive/checksum and embedded-build-information checks. Verify the
  executable packaged into the archive is the validated injected binary.
- Use CHANGELOG alongside implementation, SPEC, and README for accurate release
  notes, highlighting the default-output change and `--bytes` migration path.
  Keep amd64 as the existing release artifact scope; platform support does not
  itself authorize a new arm64 release artifact.

Neither README.md nor tasks/prepare-release.md is modified by task 005.

## Review decisions and compatibility concerns

Task 005 explicitly supersedes the v0.1 exclusions of automatic units/version
flags and its byte-only default. No other requirement conflict was identified.
The proposed details needing human review are recorded in SPEC 10.12–10.14:

| Question left open by the assignment | Proposed resolution |
| --- | --- |
| Version name and tag spelling | `dupfind`, exact tag including leading `v`; uninjected builds use `dev` |
| Rounding ties and boundary carry | Half up to hundredths; promote rounded 1024; recompute from exact bytes |
| Byte-option repetition and placement | Idempotent aliases before the root/separator; no trailing options |
| Full numerical range | Preserve uint64 accounting; format through EiB with safe integer intermediates |

Default report text changes intentionally and may affect scripts. Explicit byte
mode preserves report layout and counts, including the literal plural `bytes`.
Help text changes to advertise new options. No new machine-readable format or
new scan behavior is proposed. Human review of these concrete policies is the
remaining prerequisite before their implementation; this plan makes no approval
claim on the owner's behalf.

## Test and documentation discipline

Each implementation assignment must inspect branch/status, preserve user edits,
format Go changes with gofmt, run `go test ./...` and `go vet ./...`, and review
`go doc -cmd -u -all` plus comments for changed declarations. Explain contracts,
non-obvious integer arithmetic, and errors without restating obvious code.
Use standard-library tests, `t.TempDir`, synthetic data, and existing narrow seams;
all filesystem fixtures and build outputs stay in designated temporary areas.
Never use personal files or create privileged fixtures. Report capability skips.
For reproducible defects, first demonstrate a failing regression test, fix it,
then pass that test and the relevant complete suite; retain the regression test.

Conclude each assignment with files changed, behavior, checks/results, remaining
issues, and important concepts. Documentation-only task 005 requires consistency
and diff checks, not claims that unimplemented behavior has passed runtime tests.
