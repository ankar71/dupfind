# Task 002 — Refine the project specification

Read the existing SPEC.md.

I have made the following design decisions.

## Decision 1 — Comparison strategy (10.1)

Use a three-stage algorithm:

1. Group files by size and eliminate singleton groups.
2. Calculate SHA-256 for the first 16 KiB of each
   remaining file, or the entire file if smaller.
3. Calculate the full SHA-256 only for larger files
   with matching sizes and partial hashes.

Files of 16 KiB or less must not be hashed twice.

Accept matching full SHA-256 hashes and file sizes as
sufficient evidence of duplication.

Exclude byte-by-byte verification from v0.1.
It may be introduced as an optional feature later.

## Decision 2 — Space accounting (10.2)

Report both logical file size and allocated disk space.

Report both logical and allocated space estimates
for redundant copies.

Account for the possibility that files with identical
contents may occupy different amounts of disk space.

Document any remaining ambiguities concerning the
calculation of recoverable allocated space.

## Decision 3 — Display units

Report all sizes in bytes.

Exclude automatic selection of display units according
to magnitude (kB, MB, GB, etc.) from v0.1.

## Remaining open questions

Resolve all remaining open questions using your best
judgment from the perspective of a typical Linux user.

Prioritize:
- Predictable and intuitive behaviour.
- Data safety and correctness.
- Consistency with established Unix conventions.
- Simplicity of implementation.
- Minimal complexity appropriate for version 0.1.

Do not override decisions I have already made.

Document each decision and briefly explain its rationale.
If a decision involves a significant trade-off, identify
the alternatives you considered.

Ensure that the resulting specification is internally
consistent and ready for implementation.

## Instructions

Update SPEC.md to incorporate these decisions.

- Update all affected sections, including acceptance
  criteria and example output.
- Preserve existing requirement numbering where possible.
- Add excluded features to section 9.
- Record resolved decisions in section 10.
- Identify any new ambiguities introduced by my decisions.
- Provide a summary of your modifications.

Modify only SPEC.md.

Do not implement any source code.
Do not stage or commit any changes.
