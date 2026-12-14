# Prepare a GitHub release

## Objective

Prepare a GitHub release for the Git tag specified by the user. Use that tag's implementation and corresponding documentation as the authoritative release source, rather than assuming features from the current working tree or a particular software version. Current project policies and this selected task govern authorization and execution; tagged documentation determines release-specific behavior and verification requirements.

## Pre-release verification

- Verify the repository identity and remote URL; clarify the intended repository or remote if ambiguous.
- Verify that the working tree is clean.
- Verify that the requested tag exists locally and on the live remote and resolves to the same commit. For an annotated tag, also verify that the tag object matches.
- Verify GitHub CLI authentication.
- Verify that a release for this tag does not already exist, subject to the recovery rules below.
- Obtain the expected GitHub noreply identity or identities from the owner or an owner-designated trusted account/configuration source. Do not infer approval solely from existing Git history or embed personal email addresses in project files.
- Verify the author and committer identities of the tagged commit and, for an annotated tag, its tagger identity against those approved identities. A lightweight tag has no tagger identity; record that check as not applicable.

Stop and report any discrepancies or missing identity authorization. Do not rewrite identities or change tags to satisfy a prerequisite.

## Validation

- Inspect the selected revision's SPEC.md, PLAN.md, README.md, CHANGELOG.md and acceptance record where present. Establish its required behavior, build mechanism and verification criteria; stop if those cannot be determined. Do not substitute newer feature requirements or execute historical task files.
- Build and test the exact tagged revision in an isolated temporary directory without changing the project's active branch or modifying project files.
- Execute the complete test suite for that revision.
- Run go vet.
- Apply the verification outcome policy in AGENTS.md. Report permitted environment-dependent skips, their reasons and their effect on coverage.

Stop on failed mandatory checks or unexecuted mandatory checks that are not explicitly permitted skips. Keep verification evidence tied to the selected tag and resolved commit.

## Build artifacts

Build a standalone Linux amd64 executable from the verified tagged revision.

- Disable CGO.
- Use -trimpath.
- Strip debugging information.
- If that revision requires version reporting, derive the build version from the verified tag according to its documented contract, preserving the tag's exact spelling where required. Use that revision's documented linker-injection mechanism, such as `-s -w -X main.version=TAG` when supported. Pass linker flags as one correctly quoted argument; never evaluate tag text as shell code.
- Verify the resulting executable and its documented help output.
- If version reporting is required, verify every documented version option, successful exit status, exact expected stdout including its terminating newline, and empty stderr. Compare exact output bytes; shell command substitution alone strips trailing newlines.
- Repeat required version verification without Git available on PATH. The executable must not invoke Git or another helper at runtime.
- Smoke-test the default report and each size-reporting mode required by the tagged specification using disposable synthetic fixtures. Check size fields, stream separation and exit status. Keep captured outputs outside the scan root.
- Features absent from the tagged requirements, such as version options or alternative size-reporting modes in older revisions, are not applicable checks; report the supporting documentation. Do not treat a required but missing or failing feature as not applicable.
- Stop if required version injection is absent or mismatched, a version-enabled release binary reports its development default, or any required artifact verification fails. Do not package an unverified binary.
- Check embedded build information for unintended personal information.

Create the following artifacts, using the selected tag as VERSION:

- dupfind-VERSION-linux-amd64.tar.gz
- SHA256SUMS.txt

Verify the archive contents and checksum. Verify that the archived executable is byte-for-byte identical to the validated executable, including its injected version when applicable.

Keep generated artifacts outside the repository.

## Release notes

Generate release notes from the tagged implementation and that revision's SPEC.md, README.md and CHANGELOG.md where present. Do not use newer working-tree documentation to claim features or evidence for an older release.

Include:

- Project summary.
- Supported platforms and explicit verification limitations.
- Actual changes affecting compatibility and any migration guidance relevant to this release.
- A link to the README at the selected tag for details.

Do not claim unsupported functionality.

## GitHub release

When this task is explicitly selected for execution, creating one draft release for the verified existing remote tag and uploading its two newly generated assets are authorized. Publishing is not authorized.

Before creation, recheck that the live tag still matches the validated tag and commit and that no release exists for it. Stop on changed tag identity; use the recovery rules if an uncertain earlier request may already have created the release.

Use GitHub CLI with --verify-tag to prevent accidental tag creation.

Attach the compressed executable and SHA256SUMS.txt as release assets. Verify that both assets were uploaded successfully and match the validated artifacts.

## Recovery after interruption

Inspect the remote release and assets before retrying any uncertain creation or upload request. Never assume a network error means the operation failed.

If the release is reliably identified as the result of this assignment and is complete, verify its tag, commit, draft status and assets and report the existing result instead of recreating it. If its state changed unexpectedly, provenance is uncertain or the release is incomplete, stop and report the exact state. Request explicit authorization before repairing the existing release or uploading missing or replacement assets; do not duplicate operations or overwrite artifacts.

If creation is confirmed not to have occurred, revalidate prerequisites and any evidence that no longer applies before retrying within the original authorization. Summarize verified state, artifacts and outstanding permissions; no persistent recovery journal is required.

## Restrictions

- Do not modify project files.
- Do not stage or create commits.
- Do not create, modify or delete Git tags.
- Do not create, switch, rename, merge or delete project branches.
- Do not rewrite Git history.
- Do not push commits or tags.
- Do not modify repository visibility or remote configuration.
- Do not overwrite an existing release or its assets; recovery repairs require explicit authorization.
- Do not publish the draft without explicit approval.
- Never expose authentication credentials or unnecessarily repeat identity email addresses in reports.

## Final report

Provide:

- Release tag and resolved commit hash.
- Verification results, permitted skips and not-applicable checks with reasons.
- Artifact names and sizes.
- SHA-256 checksum.
- Generated release notes.
- URL and current state of the draft release, including any incomplete operation or required recovery authorization.
