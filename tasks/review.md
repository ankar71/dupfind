Review the scope explicitly requested by the owner or delegating assignment. If no narrower scope is specified, review all uncommitted changes. Include staged, unstaged and relevant untracked files, including documentation and task files, not only Go source.

Identify the base commit (normally HEAD for an uncommitted review), the reviewed commit when applicable, and the in-scope files or stage. Inspect the actual changes and relevant surrounding code or documents. Consult AGENTS.md, SPEC.md and PLAN.md as applicable; do not treat future stages as missing functionality.

In addition to your normal review criteria, examine:

- Compliance with SPEC.md.
- Compliance with the assigned scope and relevant stage of PLAN.md.
- Idiomatic Go programming where applicable.
- Unnecessary complexity.
- Resource management.
- Test coverage.
- Documentation completeness and authorization boundaries.

For each finding, provide severity, relevant filenames and line numbers, objective evidence, practical consequences and a proposed correction. Distinguish genuine defects and unresolved correctness or safety concerns from optional improvements. Report no findings when none are identified.

State which checks you performed independently, which results were supplied by the implementer and which checks remain unverified. Apply the verification outcome policy in AGENTS.md.

Review evidence applies only to the assessed changes. If the scope, baseline or content changes, assess whether the evidence remains applicable and repeat affected verification and review before recommending a commit. Use existing Git state and the review report; no additional persistent snapshots or tracking infrastructure are required.

Do not modify project files, stage or commit changes, or implement corrections. Checks may use designated temporary areas under AGENTS.md. Report findings to the owner or coordinator; the delegating assignment controls subsequent actions and stopping conditions.
