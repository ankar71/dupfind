# Prepare DupFind v0.2.0 specification and development plan

## Objective

Prepare the project documentation for the next release of DupFind, version 0.2.0.

Examine the existing implementation, SPEC.md, PLAN.md, README.md and release preparation workflow.

Preserve all existing functionality except where explicitly modified by the following requirements.

## Feature 1 — Version reporting

Introduce two equivalent command-line options:

- -v
- --version

Both options must display the application name and version, followed by a newline, on stdout.

Successful version reporting must return exit status 0 and must not initiate filesystem scanning.

Version options must be accepted only as standalone arguments, consistently with the existing help options.

Use a development version value of "dev".

Release builds must support version injection through Go linker flags, with the version derived from the release Git tag.

Version reporting must work without Git being installed at runtime.

## Feature 2 — Human-readable sizes

Introduce automatic magnitude-based formatting of file sizes using IEC binary units:

B, KiB, MiB, GiB, TiB, PiB and EiB.

Requirements:

- Use powers of 1024.
- Display bytes as integers.
- Display larger units with up to two decimal places.
- Remove unnecessary trailing zeros.
- Separate values and units with one space.
- Handle rounding across unit boundaries consistently.
- Apply formatting to logical sizes, allocated sizes and all relevant summary totals.
- Preserve exact integer arithmetic internally.
- Apply rounding only during presentation.
- Handle the full supported numerical range safely.

## Feature 3 — Exact byte reporting

Introduce the equivalent options:

- -b
- --bytes

These options must preserve the exact byte-based reporting behaviour of v0.1.0.

Human-readable formatting becomes the default.

Maintain compatibility with the end-of-options separator and directory names beginning with a hyphen.

## Documentation requirements

1. Update SPEC.md to describe the complete v0.2.0 behaviour.

2. Preserve existing requirement numbering wherever practical.

3. Update all affected examples, acceptance criteria, edge cases and exclusions.

4. Prepare a revised PLAN.md describing incremental implementation stages for v0.2.0.

5. Create CHANGELOG.md with entries for v0.1.0 and the forthcoming v0.2.0 release.

6. Identify required changes to README.md and tasks/prepare-release.md for later implementation.

## Design review

Identify any remaining ambiguities, compatibility concerns and significant technical decisions.

Recommend simple, idiomatic solutions consistent with the existing architecture.

## Restrictions

- Do not implement source code.
- Do not modify AGENTS.md.
- Do not modify the release workflow yet.
- Do not create Git tags or releases.
- Do not stage, commit or push changes.

Provide a summary of the proposed modifications for human review.