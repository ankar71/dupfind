# AGENTS.md

## 1. Project context

DupFind is a standalone Linux command-line utility
written in Go for identifying duplicate files.

This project also serves as a learning exercise in
agentic software development and Go programming.

## 2. Source of truth

- SPEC.md defines the approved product requirements.
- Read SPEC.md before implementing functionality.
- Follow the current assignment in the tasks directory when explicitly instructed to execute it.
- Do not execute previous or future assignments automatically.
- Report inconsistencies between requirements and assignments before proceeding with affected work.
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
- Never modify files outside the designated test area
  during filesystem tests.
- Run applicable tests after implementation.
- Run go vet when applicable.
- Investigate and correct failures introduced by your changes.
- Report any remaining failures or limitations.

## 6. Defect correction policy

When correcting a reproducible defect:

- Create a regression test that reproduces the defect before modifying the implementation.
- Demonstrate that the test fails for the expected reason.
- Implement the correction.
- Demonstrate that the regression test passes.
- Execute the complete relevant test suite.
- Retain the regression test permanently.

If the defect cannot be reproduced, investigate and
report the discrepancy before making speculative changes.

## 7. Git policy

- You may inspect Git status, history and differences.
- Do not stage files unless explicitly instructed.
- Do not create commits unless explicitly instructed.
- Do not create or switch branches without permission.
- Do not discard existing changes.
- Do not push to remote repositories.
- Do not modify Git configuration.
- Follow the Conventional Commits specification.
- Use concise commit messages in English.
- Stage only files relevant to the current assignment.
- Never commit generated binaries or temporary files.
- Verify repository status after committing.
- Report the commit hash and commit message



## 8. Educational objectives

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
