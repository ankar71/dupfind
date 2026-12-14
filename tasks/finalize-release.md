# Task: Finalize release

## Objective

Prepare the repository for the release version specified by the user. Ensure that the implementation, documentation and repository state are consistent and ready for tagging.

Follow AGENTS.md throughout this assignment.

## 1. Preconditions

- Obtain the intended release version from the user. Do not infer it from Git history.
- Verify that the specified version follows the project's semantic versioning convention.
- Inspect and report the active branch and working tree status.
- Verify that the active branch is main.
- Verify that the working tree and staging area are clean.
- Verify that the local main branch matches the live remote main branch.
- Verify that the intended release tag does not already exist locally or remotely.
- Verify that no GitHub release or draft release already exists for the intended version.
- Verify Git identities according to the Git identity verification policy in AGENTS.md.
- Verify that all implementation stages for the intended release have been completed.
- Verify that all required acceptance criteria have been satisfied.

Stop and report any failed or unverifiable precondition before modifying project files.

## 2. Documentation consistency

Inspect the following documents where present:

- SPEC.md
- PLAN.md
- README.md
- CHANGELOG.md
- ACCEPTANCE.md

Verify that:

- The documented features correspond to the actual implementation.
- Command-line options, defaults and examples are accurate.
- Installation and build instructions remain valid.
- Version references are consistent with the intended release.
- Completed implementation stages are correctly recorded.
- Acceptance records accurately reflect completed verification.
- No unresolved decisions or incomplete requirements affect the intended release.
- Documentation does not claim unsupported or future functionality.

Report any substantive discrepancy and stop for clarification. Do not independently redefine approved requirements or acceptance criteria.

## 3. Finalize CHANGELOG.md

- Verify that the changelog contains an entry covering the intended release.
- Compare the entry against the changes introduced since the previous release, using Git history and the approved project documentation.
- Ensure that all significant user-visible changes are accurately described.
- Remove any unreleased designation associated with the intended version.
- Record the release version and release date using the existing changelog convention.
- Use the release date supplied by the user or, if none is supplied, the current local calendar date.
- Use ISO 8601 date format (YYYY-MM-DD).
- Preserve all historical release entries.
- Preserve or create a separate empty Unreleased section for future development if consistent with the existing changelog convention.
- Verify any version-specific links and comparison references.

Do not invent release information or silently include unrelated changes.

## 4. Permitted modifications

This assignment explicitly authorizes modifications to the following files when necessary for release finalization:

- CHANGELOG.md
- README.md
- PLAN.md
- ACCEPTANCE.md

Modifications must be limited to release metadata, documentation accuracy and recording previously established completion or verification results.

Do not modify:

- Application source code.
- Test source code.
- SPEC.md.
- AGENTS.md.
- Task files.
- Build or dependency configuration.
- Historical release information.

Do not create acceptance evidence for checks that have not actually been performed.

If release finalization requires changes outside the permitted scope, stop and request authorization.

## 5. Verification

After completing permitted modifications:

- Run the full project test suite.
- Run go vet ./...
- Verify Go source formatting without modifying source files.
- Verify that the application builds successfully.
- Verify the reported application version using the documented release build mechanism and intended version.
- Verify the documented command-line interface.
- Perform any additional mandatory verification required by AGENTS.md and the approved release plan.
- Run git diff --check.
- Inspect all proposed changes for unintended modifications.

Keep generated binaries and temporary artifacts outside the repository.

Report failed checks, skipped tests and environmental limitations.

Failed or unexecuted mandatory checks block completion unless the applicable project policy explicitly permits the limitation.

Do not automatically correct implementation defects discovered during verification. Report them and stop for discussion.

## 6. Independent review

Request a fresh independent reviewer to examine the proposed release finalization.

The reviewer must verify:

- Consistency between the intended release version and project documentation.
- Accuracy and completeness of the changelog entry.
- Correct release date and release status.
- Consistency between documented and implemented functionality.
- Compliance with the permitted modification scope.
- Adequacy of verification evidence.
- Absence of unintended changes.
- Readiness for tagging.

The reviewer must identify any findings, their severity, supporting evidence and recommended corrections.

If a confirmed defect is found or a review finding remains unresolved, stop and present it to the user before making further changes.

Do not commit changes while blocking findings remain unresolved.

## 7. Commit

This task explicitly authorizes staging and committing permitted release finalization changes on main after successful verification and independent review.

- Stage only files modified as part of this assignment.
- Verify that the staged content matches the reviewed changes.
- Follow the Git policy in AGENTS.md.
- Use a Conventional Commit message following this pattern:

  docs(release): finalize vX.Y.Z

- Do not create an empty commit if no changes are necessary.
- Verify that the working tree is clean after committing.
- Verify the identity of the resulting commit according to AGENTS.md.
- Report the full commit hash and commit message.

If the reviewed changes have been modified before committing, repeat the affected verification and review steps.

## 8. Restrictions

- Do not push commits.
- Do not create, modify or delete Git tags.
- Do not create, switch, merge, rename or delete branches.
- Do not create or modify GitHub releases.
- Do not upload release artifacts.
- Do not rewrite Git history.
- Do not execute tasks/prepare-release.md.

Release tagging, pushing and subsequent release preparation require separate authorization.

## 9. Interruption and recovery

If execution is interrupted, inspect the repository state before resuming.

- Identify the intended release version, original commit, completed steps and outstanding work.
- Preserve all existing user modifications.
- Resume only when changes can be reliably attributed to the interrupted assignment.
- If a finalization commit already exists, verify its contents and avoid creating a duplicate commit.
- Repeat verification and review whenever previous evidence is missing or no longer applicable.
- Stop and request clarification if the repository state or authorization is uncertain.

## 10. Completion report

Provide a concise report containing:

- Intended release version.
- Release date.
- Active branch.
- Previous release version, if applicable.
- Files modified.
- Summary of documentation changes.
- Changelog finalization status.
- Verification results.
- Skipped checks and limitations.
- Independent review results.
- Commit hash and message, if created.
- Final working tree status.
- Local and remote synchronization status.
- Outstanding issues, if any.

Clearly state whether the local repository is ready to be pushed and tagged.

Provide the suggested manual Git commands for the next steps without executing them.