# Implement the remaining development stages

## Objective

Implement all remaining incomplete stages of PLAN.md
sequentially until the project is complete.

Follow SPEC.md, PLAN.md and AGENTS.md throughout
the development process.

## Initial preparation

- Inspect the current repository and Git history.
- Identify the last successfully completed stage.
- Identify the remaining implementation stages.
- Verify that the Git working tree is clean.
- If unexpected uncommitted changes exist, stop
  and request clarification.

Briefly present the intended execution sequence
before beginning. No confirmation is required to
start implementation.

## Execution procedure

For each remaining stage, perform the following
steps in order.

### Step 1 — Implementation

- Implement only the current stage.
- Follow the approved architecture and requirements.
- Preserve the functionality of previous stages.
- Do not introduce functionality belonging to
  subsequent stages.
- Follow all applicable project conventions.

### Step 2 — Verification

- Format all modified Go source files.
- Execute the complete automated test suite.
- Run go vet.
- Perform all stage-specific verification required
  by PLAN.md.
- Verify documentation completeness.
- Correct ordinary compilation and development
  errors encountered during implementation.

If verification cannot be completed successfully,
stop and report the problem.

### Step 3 — Independent review

Delegate the review of the current stage to a fresh
subagent with its own review context.

The reviewer must:

- Follow the instructions in tasks/review.md.
- Examine all relevant uncommitted changes,
  including new and untracked files.
- Consult SPEC.md, PLAN.md and AGENTS.md.
- Respect the scope of the current stage.
- Report findings with supporting evidence.
- Make no modifications to project files.

Wait for the review to finish before proceeding.

### Step 4 — Evaluate the review

If the reviewer identifies any defects, specification
violations, significant testing deficiencies or
unresolved correctness concerns:

- Stop execution immediately.
- Do not implement corrections automatically.
- Do not commit the current stage.
- Do not proceed to subsequent stages.
- Preserve the current working tree for inspection.

Present each finding with:

- Severity.
- Description.
- Relevant filenames and line numbers.
- Explanation of the underlying cause.
- Practical consequences.
- Proposed solution.
- Alternative solutions, where applicable.

Discuss the findings with me and await my explicit
instructions.

Clearly distinguish actual defects from purely
optional improvements.

If only optional improvements are identified,
report them and continue without implementing them.

If the independent review cannot be performed,
stop and report the reason. Do not silently skip it
or substitute a self-review.

### Step 5 — Commit

If all verification checks pass and the independent
review identifies no blocking findings:

- Stage only files relevant to the completed stage.
- Inspect the staged changes.
- Create a separate Git commit for that stage.
- Follow the Conventional Commits convention.
- Use a concise, descriptive commit message.
- Exclude generated binaries and temporary files.
- Verify the repository state after committing.

Report the completed stage, verification results,
review outcome and commit hash.

### Step 6 — Continue

Proceed automatically to the next incomplete stage
and repeat the entire procedure.

Do not request confirmation between successfully
completed stages.

## Resuming after intervention

If execution was suspended because of review findings,
resume only after receiving my explicit instructions.

After implementing approved corrections:

- Repeat the complete verification procedure.
- Perform a new independent review.
- Commit only if the stage passes all checks.
- Continue with the remaining stages when authorized.

## Git authorization

You are explicitly authorized to stage and commit
changes for each successfully verified and reviewed
stage.

You are not authorized to:

- Push changes to remote repositories.
- Rewrite Git history.
- Amend previous commits.
- Discard existing changes.
- Create or switch branches.
- Modify Git configuration.

## Additional restrictions

- Do not modify SPEC.md, PLAN.md, AGENTS.md or
  existing task files.
- Do not change approved requirements.
- Do not introduce external dependencies.
- Do not silently relax acceptance criteria.
- Do not suppress failing tests.
- Do not bypass sandbox restrictions or approval
  requirements.

If a significant architectural decision or requirement
ambiguity arises, stop and request clarification.

## Final report

After completing all remaining stages, provide:

1. A summary of each implemented stage.
2. The corresponding Git commit hashes.
3. Test and verification results.
4. Independent review results.
5. Any skipped tests and their justification.
6. Remaining limitations and optional improvements.
7. Overall compliance with SPEC.md.
8. Readiness for the v0.1 release.

Do not publish a release or push any commits.