# Multi-agent code review

## Objective

Conduct an independent multi-agent review of the implementation stage specified by the user.

Use the scope, baseline and evidence-validity rules in tasks/review.md. Review all relevant staged, unstaged and untracked changes, including documentation and workflow files.

## Review process

Spawn three fresh independent subagents with their own review contexts and have them work in parallel. Provide each with the same stage scope, base commit and available verification evidence.

Each subagent must follow tasks/review.md and examine the actual changes, SPEC.md, PLAN.md and AGENTS.md. If any required independent review cannot be completed, stop and report the reason; do not silently reduce the reviewer count or substitute self-review.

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
- Dismiss a demonstrable false positive only with objective supporting evidence; report every dismissal and its justification.
- Resolve conflicting recommendations using evidence; unresolved correctness or safety concerns remain blocking.
- Classify confirmed findings by severity and distinguish blocking findings from optional improvements.

State whether the evidence still applies to the current changes. Repeat affected verification and review if intervening changes invalidate it. Report readiness only when mandatory verification satisfies AGENTS.md and no blocking findings remain; this review does not authorize a commit or continuation.

## Final report

Provide the following sections:

1. Executive summary.
2. Individual subagent findings.
3. Confirmed defects and unresolved correctness or safety concerns.
4. Specification deviations.
5. Missing or inadequate tests.
6. Optional improvements.
7. Recommended corrective actions.
8. Dismissed findings with supporting evidence and justification.
9. Verification performed independently, supplied evidence and outstanding checks.
10. Recommendation on readiness for commit.

## Restrictions

- Do not modify project files.
- Do not implement corrections.
- Do not stage or commit changes.
- Do not proceed to subsequent development stages.
