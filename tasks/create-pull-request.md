# Create a Pull Request

## Objective

Create a GitHub Pull Request for the current development branch. Use origin as the authoritative remote and main as the base branch unless the owner explicitly instructs otherwise.

## Preliminary verification

- Inspect the active branch and working tree.
- Resolve the authoritative remote URL and intended GitHub repository, head branch and base branch. Stop and clarify if the target is ambiguous.
- Verify that the active branch is not main or the selected base branch and that the working tree is clean.
- Fetch the necessary head and base branch references into their remote-tracking references with tag following disabled (for example, --no-tags), without changing local branches, tags or remote configuration.
- Verify that the development branch has been pushed and that the local head, fetched remote-tracking head and live remote head point to the same commit. Check the fetched base against the live remote base; cached references alone are insufficient.
- Verify that no open Pull Request already exists for the same head repository/branch and base repository/branch, subject to the recovery rules below.
- Verify that GitHub CLI is authenticated for the intended repository.

If any prerequisite is not satisfied, stop and report the problem. Do not repair a branch mismatch by pushing, merging or switching branches.

## Analysis

- Examine the commits introduced by the development branch relative to the fetched base branch.
- Examine the cumulative differences from the merge base of the selected head and fetched base to the head; do not confuse unrelated base-branch changes with the proposed changes.
- Consult SPEC.md, PLAN.md, README.md and CHANGELOG.md for the proposed head revision.
- Identify new features, bug fixes, architectural changes and documentation updates.
- Identify any changes affecting backward compatibility.
- Verify that relevant mandatory check results apply to the proposed head revision and scope. Identify the tested revision and distinguish supplied results from checks performed during this task. Run missing applicable checks when permitted; apply the verification outcome policy in AGENTS.md.

Stop before creating the Pull Request if any mandatory check fails. Missing or inapplicable mandatory evidence also blocks creation unless the unexecuted check is an explicitly permitted environment-dependent skip. Disclose all permitted skips and remaining limitations.

## Pull Request contents

Prepare a concise and informative title and a structured Markdown description containing:

1. Summary.
2. New features and improvements.
3. Significant implementation decisions.
4. Backward compatibility considerations.
5. Testing and verification.
6. Documentation changes.
7. Known limitations, if any.

Describe the actual implementation accurately. Do not claim functionality or verification that has not been established.

## Authorization

When this task is explicitly selected for execution, you are authorized to fetch the necessary remote-tracking branch references and create one regular GitHub Pull Request using GitHub CLI, not a draft.

Use the verified current development branch as the head and the selected base branch in the intended repository. Immediately before creation, recheck local and live remote head/base commits and the absence of an existing matching Pull Request. If they changed, refresh the affected analysis and verification before proceeding; stop on an unresolved mismatch.

Fetching does not authorize pushing, changing local branches, modifying tags or changing remote configuration.

## Recovery after interruption

Inspect remote state before retrying an uncertain creation request, including matching open, closed and merged Pull Requests. Never assume a network error means creation failed.

If a Pull Request is reliably identified as the result of this assignment, verify its repository, head/base branches and commits and report the existing result and its current state instead of creating another. If provenance or outcome is uncertain, or the existing result needs repair, stop and request instructions. Do not edit, reopen or duplicate an existing Pull Request without explicit authorization.

If creation is confirmed not to have occurred, repeat the affected prerequisites and verification before retrying within the original authorization. Summarize the established state and any remaining blockers; no persistent recovery journal is required.

## Restrictions

- Do not modify project files.
- Do not stage or create commits.
- Do not push commits or tags.
- Do not create, switch, rename, merge or delete local branches.
- Do not merge the Pull Request.
- Do not create or publish a release.
- Do not modify repository settings.

## Final report

Report the Pull Request number, title, source and destination repositories and branches, head and base commit IDs used for verification, verification results and limitations, mergeability status and URL. If GitHub has not determined mergeability, report it as unknown rather than claiming success or failure.
