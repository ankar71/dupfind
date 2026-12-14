# Implement the remaining development stages

## Objective

Implement all remaining incomplete stages of PLAN.md sequentially for the target release specified by the project owner.

Follow SPEC.md, PLAN.md and AGENTS.md throughout the development process.

## Initial preparation

- Inspect the repository, active branch, working tree and Git history.
- Confirm that the target release is consistent with SPEC.md and PLAN.md.
- Identify the last successfully completed stage and the remaining implementation stages.
- Verify that the working tree is clean before starting a new execution.
- If unexpected uncommitted changes exist, stop and request clarification.

Briefly present the intended execution sequence before beginning. No confirmation is required to start implementation when all prerequisites are satisfied.

## Execution procedure

For each remaining stage, perform the following steps in order.

### Step 1 — Implementation

- Implement only the functionality assigned to the current stage.
- Follow the approved architecture and requirements.
- Preserve existing functionality unless explicitly superseded by the approved specification.
- Follow all applicable project conventions.

### Step 2 — Verification

- Format all modified Go source files with gofmt.
- Execute the complete automated test suite.
- Run go vet ./...
- Perform all stage-specific verification required by PLAN.md.
- Verify documentation completeness and accuracy.
- Correct ordinary compilation, testing and development errors encountered during implementation.
- Repeat verification after corrections.
- Report any skipped tests and their justification.

If verification cannot be completed successfully, stop and report the problem.

### Step 3 — Independent review

Delegate the review of the current stage to a fresh subagent with its own review context.

The reviewer must:

- Follow the instructions in tasks/review.md.
- Examine all relevant uncommitted changes, including new and untracked files.
- Consult SPEC.md, PLAN.md and AGENTS.md.
- Respect the scope of the current stage.
- Report findings with supporting evidence.
- Make no modifications to project files.

Wait for the independent review to finish before proceeding.

If the independent review cannot be performed, stop and report the reason. Do not silently skip it or substitute a self-review.

### Step 4 — Evaluate the review

Treat the following findings as blocking:

- Functional defects.
- Specification violations.
- Significant testing deficiencies.
- Unresolved correctness or safety concerns.
- Regressions affecting previously implemented functionality.

If any blocking findings are identified:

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

Discuss the findings with the project owner and await explicit instructions.

Clearly distinguish blocking findings from purely optional improvements.

If only optional improvements are identified, report them and continue without implementing them.

### Step 5 — Commit

If all required verification checks pass and the independent review identifies no blocking findings:

- Stage and commit the completed stage in accordance with the Git policy in AGENTS.md.
- Inspect the staged changes before committing.
- Create one commit per completed stage by default.
- Use separate commits for logically independent documentation or workflow modifications when appropriate.
- Verify that the working tree is clean after committing all changes associated with the stage.

Report the completed stage, verification results, review outcome, commit hashes and commit messages.

### Step 6 — Continue

Proceed automatically to the next incomplete stage and repeat the entire procedure.

Do not request confirmation between successfully completed stages.

## Resuming after intervention

If execution was suspended because of blocking review findings, resume only after receiving explicit instructions from the project owner.

After implementing approved corrections:

- Repeat the complete verification procedure.
- Perform a new independent review.
- Commit only if the stage satisfies all required checks.
- Continue with the remaining stages when authorized.

## Resuming after technical interruption

If execution was interrupted by a usage limit, session interruption, connectivity problem or other technical failure:

- Inspect the repository, Git history and working tree.
- Determine the last successfully completed stage and the state of any partially completed work.
- Preserve existing modifications.
- Distinguish work performed during the interrupted assignment from unrelated user modifications.
- Request clarification if the origin or purpose of existing changes is uncertain.
- Resume from the last reliably established execution point.
- Repeat any verification or review whose successful completion cannot be established.
- Do not duplicate previously completed commits.
- Preserve all existing authorization requirements and stopping conditions.

## Git authorization

The project owner explicitly authorizes staging and committing changes for each successfully verified and independently reviewed stage.

This authorization includes documentation and workflow modifications permitted by this assignment.

All Git operations remain subject to the Git policy in AGENTS.md.

No additional Git or remote repository permissions are granted by this assignment.

## Project documentation and workflow modifications

- You may create or modify documentation and task files when explicitly required by the approved implementation plan.
- Before the first modification of an existing document or task file during a stage, verify that its current version is committed to Git.
- If the file contains pre-existing uncommitted changes, stop and request clarification unless those changes belong to the current interrupted assignment.
- Do not automatically commit changes made by the project owner.
- Preserve existing content and functionality unrelated to the current assignment.
- Include all documentation and workflow modifications in the independent review of the corresponding implementation stage.
- Do not modify SPEC.md, PLAN.md, AGENTS.md, tasks/review.md or the currently executing task file without separate explicit authorization from the project owner.
- Do not weaken existing verification procedures, approval requirements or stopping conditions.

## Additional restrictions

- Do not change approved requirements.
- Do not introduce external dependencies.
- Do not relax acceptance criteria.
- Do not suppress failing tests.
- Do not bypass sandbox restrictions or approval requirements.

If a significant architectural decision or requirement ambiguity arises, stop and request clarification.

## Final report

After completing all remaining stages, provide:

1. A summary of each implemented stage.
2. The corresponding Git commit hashes and messages.
3. Test and verification results.
4. Independent review results.
5. Any skipped tests and their justification.
6. Remaining limitations and optional improvements.
7. Overall compliance with SPEC.md.
8. Final Git branch and working tree status.
9. Readiness for the target release.