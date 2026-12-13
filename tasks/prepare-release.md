# Prepare a GitHub release

## Objective

Prepare a GitHub release for the version specified by the user.

## Pre-release verification

- Verify the repository identity and remote URL.
- Verify that the working tree is clean.
- Verify that the requested tag exists locally and remotely and resolves to the same commit.
- Verify GitHub CLI authentication.
- Verify that a release for this tag does not already exist.
- Check that commit and tag email addresses use the approved GitHub noreply address.

Stop and report any discrepancies.

## Validation

- Build and test the exact tagged revision in an isolated temporary directory.
- Execute the complete test suite.
- Run go vet.
- Report skipped tests and their reasons.

Stop if validation fails and report the problem.

## Build artifacts

Build a standalone Linux amd64 executable.

- Disable CGO.
- Use -trimpath.
- Strip debugging information.
- Verify the resulting executable.
- Verify its help output.
- Check embedded build information for unintended personal information.

Create the following artifacts:

- dupfind-VERSION-linux-amd64.tar.gz
- SHA256SUMS.txt

Verify the archive contents and checksum.

Keep generated artifacts outside the repository.

## Release notes

Generate release notes based on the actual
implementation, `SPEC.md` and `README.md`.

Include:

- Project summary
- Supported platforms.
- Instruct the reader to see the README file for details

Do not claim unsupported functionality.

## GitHub release

Use GitHub CLI to create a draft release using
the existing remote tag.

Use --verify-tag to prevent accidental tag creation.

Attach the compressed executable and `SHA256SUMS.txt` as release assets.

Verify that both assets were uploaded successfully.

## Restrictions

- Do not modify project source files.
- Do not create or modify Git tags.
- Do not rewrite Git history.
- Do not create commits.
- Do not push commits.
- Do not modify repository visibility.
- Do not overwrite an existing release.
- Do not publish the draft without explicit approval.
- Never expose authentication credentials.

## Final report

Provide:

- Release version.
- Commit hash.
- Verification results.
- Artifact names and sizes.
- SHA-256 checksum.
- Generated release notes.
- URL of the draft release.