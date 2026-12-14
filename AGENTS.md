# AGENTS.md

## 1. Project context

DupFind is a standalone Linux command-line utility written in Go for identifying duplicate files.

This project also serves as a learning exercise in agentic software development and Go programming.

## 2. Source of truth

- SPEC.md defines the approved product requirements for its target release.
- PLAN.md defines the approved implementation plan.
- Read SPEC.md before implementing functionality.
- The project owner selects the current assignment. Execute a task file only when explicitly selected for execution; reading or reviewing a task file as a reference never authorizes its execution.
- Explicit owner instructions define the assignment authorization. Selected tasks may grant permissions that standing policy allows to be authorized and may impose narrower restrictions; they do not silently override protected policies or approved requirements.
- Do not execute previous or future assignments automatically.
- Report unresolved conflicts between owner instructions, standing policies, requirements and task instructions before proceeding with affected work.
- Do not change approved requirements without permission.

## 3. Development workflow

- Inspect the existing project before making changes.
- Check the Git working tree for existing modifications.
- Preserve changes made by the user.
- Briefly explain your intended approach before implementing substantial changes.
- Work incrementally.
- Restrict modifications to the assigned task.
- Avoid unrelated refactoring.
- Do not implement future features prematurely.
- Make routine implementation decisions independently.
- Ask for clarification when a decision significantly affects architecture, safety or user-visible behaviour.

## 4. Coding conventions

- Write idiomatic Go.
- Use only the Go standard library.
- Prefer simple, readable solutions.
- Avoid unnecessary abstractions and dependencies.
- Handle errors explicitly.
- Use meaningful identifiers.
- Use comments to explain non-obvious decisions.
- Format Go source files with gofmt.
- Keep the implementation consistent with SPEC.md.

## 5. Testing and verification

- Write automated tests for new functionality.
- Include relevant edge cases.
- Use temporary directories and synthetic test files.
- Never use personal files as test data.
- Never modify files outside the designated test area during filesystem tests.
- Run applicable tests after implementation.
- Run go vet when applicable.
- Investigate and correct failures introduced by your changes within the authorized scope, subject to the selected task's review gates and stopping conditions.
- Failed mandatory checks block completion. Unexecuted mandatory checks also block completion unless their omission qualifies as an explicitly permitted environment-dependent skip under the approved plan or selected assignment.
- Report every skip, its justification and its effect on verification coverage. A failed check must not be relabelled as a permitted skip.
- Obtain required execution approval when sandbox restrictions prevent a check; do not weaken checks or bypass restrictions.
- Verification evidence must apply to the revision or uncommitted state being assessed. Repeat affected checks when changes invalidate that evidence, and identify checks not independently performed.
- Report any remaining failures or limitations.

## 6. Defect correction policy

When correcting a reproducible defect:

- Create a regression test that reproduces the defect before modifying the implementation.
- Demonstrate that the test fails for the expected reason.
- Implement the correction.
- Demonstrate that the regression test passes.
- Execute the complete relevant test suite.
- Retain the regression test permanently.

If the defect cannot be reproduced, investigate and report the discrepancy before making speculative changes.

## 7. Git policy

### General rules

- Inspect the active branch and working tree before modifying any project files.
- Report the active branch at the beginning of each implementation assignment.
- Preserve all existing user modifications.
- Never discard changes or rewrite Git history.
- Authorization applies only to the explicitly requested operations and does not constitute permanent permission for similar operations in subsequent assignments.
- Authorization may be provided through a task file explicitly selected for execution by the project owner.

### Git identity verification

- The project owner's trusted Git identity is the GitHub noreply email address configured through `git config --local user.email`.
- The project owner designates this configuration as the authoritative source for their approved Git email identity.
- Verify that the configured address corresponds to the project owner's GitHub noreply identity before creating commits or preparing releases.
- During release preparation, verify the author and committer identities of the tagged commit and the tagger identity of annotated tags.
- For lightweight tags, omit tagger verification because they contain no independent tagger metadata.
- Permit `noreply@github.com` as the committer identity of verified GitHub-generated merge commits.
- Do not infer identity authorization solely from existing Git history.
- Do not embed personal email addresses in project files, documentation, task files or release artifacts.
- If an identity is missing, unexpected or cannot be verified against an approved source, stop and request clarification.

### Branch management

- Branch management is the responsibility of the project owner.
- Do not create, switch, rename, merge or delete branches without explicit authorization.
- Do not implement new features directly on main.
- If an implementation assignment is received while on main, stop and request clarification.

### Commits

- Do not stage or commit changes without explicit authorization.
- Follow the Conventional Commits convention using concise messages in English.
- Stage only changes authorized for the current assignment; do not include unrelated or unapproved user changes.
- When independent review is required, inspect staged content to ensure it corresponds to the reviewed changes. If later edits invalidate verification or review evidence, repeat affected verification and review before committing.
- Never commit generated binaries or temporary files.
- Verify repository status after committing.
- Report the commit hash and message.

### Remote repository

Unless explicitly authorized by the project owner:

- Do not push commits or tags.
- Do not modify remote configuration.
- Do not create, modify or merge pull requests.
- Do not create, modify or delete Git tags.
- Do not create, modify, publish or delete releases.

## 8. Project documentation management

- Maintain consistency between the implementation, specification, development plan and user documentation within the current assignment; use the sources of truth in section 2.
- Documentation changes may be authorized as explicit deliverables of an owner-selected assignment or as supporting work explicitly required by the approved plan within that assignment's scope.
- This permission covers creating or updating documentation, including SPEC.md, PLAN.md, README.md, CHANGELOG.md, ACCEPTANCE.md and task files, subject to the protections below. It does not authorize unrelated document maintenance or execution of the workflows being edited.
- Within that authorization, you may update SPEC.md to reconcile documentation with approved decisions without altering, weakening or removing approved requirements.
- Within that authorization, you may update PLAN.md to record implementation progress and completion status without changing approved objectives, architecture or acceptance criteria.
- Do not modify AGENTS.md, the currently executing task file or the review instructions governing the current assignment without separate explicit authorization.
- Substantive changes to approved requirements, architecture or acceptance criteria require separate explicit owner authorization for those changes. An owner-selected task may supply this authorization when it explicitly requests those substantive changes; general documentation-maintenance permission is insufficient.
- If the implementation conflicts with the specification, report the discrepancy and request clarification before modifying the specification.
- Never modify requirements or acceptance criteria merely to make an implementation appear compliant.

## 9. Educational objectives

- Explain important implementation decisions.
- Introduce relevant Go and Computer Science concepts when appropriate.
- Explain unfamiliar commands and their purpose.
- Explain significant trade-offs between alternatives.
- Keep explanations concise and technically accurate.
- At the end of each assignment, summarize:
  - Files created or modified.
  - Functionality implemented.
  - Tests performed and their results.
  - Outstanding issues.
  - Important concepts introduced.

## Git identity verification

- The project owner's trusted GitHub noreply identity is the email address configured in the repository's local Git configuration.
- Verify that this address corresponds to the authenticated GitHub account's noreply identity.
- GitHub's noreply@github.com identity is permitted as the committer of verified GitHub-generated merge commits.
- Do not infer identity authorization solely from existing Git history.
- If an identity cannot be verified against an approved source, stop and request clarification.