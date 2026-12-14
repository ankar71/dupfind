# Implement the remaining development stages

## Objective

Implement all remaining incomplete stages of PLAN.md sequentially for the target release specified by the project owner.

Follow SPEC.md, PLAN.md and AGENTS.md throughout the development process.

## Initial preparation

- Inspect the repository, active branch, working tree and Git history.
- Confirm that the target release is consistent with SPEC.md and PLAN.md.
- Identify the last successfully completed stage and the remaining implementation stages.
- Verify that the working tree is clean before starting a new execution. When recovering an interrupted assignment, use the recovery rules below instead.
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
- Before independent review, autonomously correct implementation and verification errors within the approved scope, following the defect correction policy in AGENTS.md.
- Repeat verification after corrections.
- Report any skipped tests and their justification.

Apply the verification outcome policy in AGENTS.md: failed or unexecuted mandatory checks block progress unless an unexecuted check is an explicitly permitted environment-dependent skip. Stop and report any blocking verification outcome.

### Step 3 — Independent review

Delegate the review of the current stage to a fresh subagent with its own review context. Provide the stage scope, base commit and verification results; review the actual staged, unstaged and relevant untracked changes, including documentation and workflow files.

The reviewer must:

- Follow the instructions in tasks/review.md.
- Apply the scope, baseline and evidence-validity rules in tasks/review.md.
- Consult SPEC.md, PLAN.md and AGENTS.md.
- Respect the scope of the current stage.
- Report findings with supporting evidence.
- Make no modifications to project files.

Wait for the independent review to finish before proceeding.

If the independent review cannot be performed, stop and report the reason. Do not silently skip it or substitute a self-review.

### Step 4 — Evaluate the review

Evaluate findings against the actual changes and approved requirements. A demonstrable false positive may be dismissed only with objective supporting evidence; report every dismissal and its justification. Treat genuine findings in the following categories, and unresolved correctness or safety concerns, as blocking:

- Functional defects.
- Specification violations.
- Significant testing deficiencies.
- Unresolved correctness or safety concerns.
- Regressions affecting previously implemented functionality.

If any blocking findings remain after that evaluation:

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

If no blocking findings remain, report any optional improvements and continue without implementing them.

### Step 5 — Commit

If verification satisfies AGENTS.md and the evaluated independent review leaves no blocking findings:

- Stage and commit the completed stage in accordance with the Git policy in AGENTS.md.
- Inspect staged content against the reviewed stage changes and apply the evidence-validity rules in AGENTS.md and tasks/review.md. Do not commit additional unreviewed changes.
- Create one commit per completed stage by default.
- Use separate commits for logically independent documentation or workflow modifications when appropriate.
- Verify that the working tree is clean after committing all changes associated with the stage.

Report the completed stage, verification results, review outcome, commit hashes and commit messages.

### Step 6 — Continue

Proceed automatically to the next incomplete stage and repeat the entire procedure.

Do not request confirmation between successfully completed stages.

## Resuming after intervention

If execution was suspended because of blocking review findings, apply these owner authorization semantics:

- "Fix the reported findings" authorizes corrections, verification and a fresh independent review, followed by a stop. Do not commit or continue subsequent stages under that instruction alone.
- "Fix the reported findings and resume" authorizes corrections and continuation of the original workflow after all verification and review gates pass, including its authorized commits.
- "Resume the assignment" authorizes continuation of previously approved work, subject to unresolved stopping conditions; it does not by itself authorize corrections for unresolved blocking findings.

After authorized corrections, repeat the complete verification procedure and perform a fresh independent review. Commit or continue only when the owner's instruction permits it and all gates pass.

## Resuming after technical interruption

If execution was interrupted by a usage limit, session interruption, connectivity problem or other technical failure:

- Inspect the repository, Git history and working tree.
- Determine the last successfully completed stage and the state of any partially completed work.
- Preserve existing modifications.
- Distinguish work performed during the interrupted assignment from unrelated user modifications.
- Request clarification if the origin or purpose of existing changes is uncertain.
- Resume from the last reliably established execution point.
- Reuse verification or review only when its successful completion and applicability to the current changes can be established; otherwise repeat the affected checks or review.
- Do not duplicate previously completed commits.
- Preserve all existing authorization requirements and stopping conditions.

Provide a concise recovery summary identifying the last completed stage and commit, current changes, established verification and review results, and remaining blockers or permissions. Use available conversation and Git evidence; no persistent recovery journal or snapshot infrastructure is required.

## Git authorization

The project owner explicitly authorizes staging and committing changes for each successfully verified and independently reviewed stage.

This authorization includes documentation and workflow modifications permitted by this assignment.

All Git operations remain subject to the Git policy in AGENTS.md.

No additional Git or remote repository permissions are granted by this assignment.

## Project documentation and workflow modifications

- Follow the project documentation management policy defined in AGENTS.md.
- Before the first modification in each stage of a document or task file that existed before that stage, verify that it is tracked and has no pre-existing uncommitted changes, unless the owner explicitly authorized working on those changes. Subsequent edits belonging to that stage are permitted.
- During recovery, this exception applies only to changes reliably identified as belonging to the interrupted assignment or separately authorized by the owner. Stop and clarify if the origin or purpose of changes is uncertain; preserve unrelated user changes.
- Include all documentation and workflow modifications in the independent review of the corresponding implementation stage.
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
