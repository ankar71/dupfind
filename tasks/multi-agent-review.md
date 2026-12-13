# Multi-agent code review

## Objective

Conduct an independent multi-agent review of the
implementation stage specified by the user.

Review all relevant uncommitted changes, including
new and untracked source files.

## Review process

Spawn three independent subagents and have them
work in parallel.

Each subagent must examine the actual implementation,
SPEC.md, PLAN.md and AGENTS.md.

### Agent A — Functional correctness

Examine:

- Functional correctness.
- Algorithmic correctness.
- Filesystem operations.
- Resource management.
- Error handling.
- Boundary conditions.
- Potential regressions.

### Agent B — Software engineering

Examine:

- Idiomatic Go.
- Code organization.
- Readability and maintainability.
- Unnecessary complexity.
- Performance considerations.
- Documentation quality.
- Compliance with project conventions.

### Agent C — Testing and specification compliance

Examine:

- Compliance with SPEC.md.
- Compliance with the relevant stage of PLAN.md.
- Automated test coverage.
- Missing edge cases.
- Reliability of existing tests.
- Compliance with acceptance criteria.

## Common instructions

All subagents must:

- Work independently.
- Respect the scope of the specified stage.
- Avoid treating future functionality as missing.
- Provide concrete evidence for every finding.
- Reference relevant filenames and line numbers.
- Distinguish defects from optional improvements.
- Avoid speculative criticism.
- Report no findings if none are identified.

## Coordinator responsibilities

Wait for all subagents to complete.

Consolidate their findings and:

- Eliminate duplicates.
- Evaluate the validity of each finding.
- Identify false positives.
- Resolve conflicting recommendations.
- Classify confirmed findings by severity.

## Final report

Provide the following sections:

1. Executive summary.
2. Individual subagent findings.
3. Confirmed defects.
4. Specification deviations.
5. Missing or inadequate tests.
6. Optional improvements.
7. Recommended corrective actions.
8. Recommendation on readiness for commit.

## Restrictions

- Do not modify project files.
- Do not implement corrections.
- Do not stage or commit changes.
- Do not proceed to subsequent development stages.