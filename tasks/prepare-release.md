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
- Derive the injected version from the requested Git tag already verified above,
  preserving its exact spelling, including a leading `v`. Build the isolated
  tagged revision with Go linker flags `-s -w -X main.version=TAG`, substituting
  that verified tag for `TAG`. Pass the flags as one correctly quoted argument;
  never evaluate tag text as shell code or substitute an unrelated working-tree
  version. The development default `dev` must not enter a release artifact.
- Verify the resulting executable.
- Verify its help output.
- Verify both `-v` and `--version`: each must exit 0, emit exactly `dupfind TAG`
  followed by one newline on stdout, and emit nothing on stderr. Compare exact
  output bytes; shell command substitution alone strips trailing newlines.
- Repeat version verification without Git available on PATH. The executable
  must not invoke Git or another helper at runtime.
- Smoke-test default IEC reports and both byte options using disposable synthetic
  fixtures. Check size fields, stream separation, and successful exit status.
  Keep fixtures and captured outputs separate, with outputs outside the scan root.
- Stop if injection is absent or mismatched, a verification fails, or the binary
  reports `dev`; do not package an unverified binary.
- Check embedded build information for unintended personal information.

Create the following artifacts:

- dupfind-VERSION-linux-amd64.tar.gz
- SHA256SUMS.txt

Verify the archive contents and checksum. Verify that the archived executable is
byte-for-byte identical to the validated version-injected executable.

Keep generated artifacts outside the repository.

## Release notes

Generate release notes based on the actual
implementation, `SPEC.md`, `README.md`, and `CHANGELOG.md`.

Include:

- Project summary
- Supported platforms and explicit verification limitations.
- The default IEC output change and `-b`/`--bytes` migration path for consumers
  requiring v0.1.0 report text.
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