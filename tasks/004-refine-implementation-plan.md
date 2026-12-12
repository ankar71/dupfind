# Task 004 - Refine implementation plan

Read the approved `SPEC.md` and the existing `PLAN.md`. Refine `PLAN.md`
only in the following two areas, preserving the approved requirements
and the proposed architecture and implementation stages.

## 1. Make references to Go source files explicit

- Use the proposed filename when referring to a specific source file,
  rather than relying on informal descriptions such as "the Linux helper file."
  For example, write "`fs_linux.go`, the file containing Linux filesystem
  access helpers."
- Explain the responsibilities of `fs_linux.go` and its relationship to
  `scan_linux.go` and the hashing code: traversal decides which entries to
  visit, while the filesystem helpers provide safe access and metadata checks.
- Clarify that "helper file" is descriptive terminology, not a special Go
  feature, separate executable, or external helper program. Explain that
  the `_linux.go` suffix restricts a file to Linux builds while it remains
  part of the same Go package.
- Apply this clarity consistently wherever the plan refers to specific files.
  Retain the single-package layout and tests beside their implementation;
  this task does not request directory or package restructuring.

## 2. Define the code documentation approach

Add an explicit documentation policy to the plan and make documentation
part of each implementation stage's completion criteria.

- Require thorough, human-readable documentation appropriate for a project
  that also teaches Go and Computer Science. Explain purpose, contracts,
  and non-obvious decisions without repeating what the code plainly says
  or turning every function into a tutorial.
- Use idiomatic Go documentation comments attached to package, type,
  function, method, and relevant constant or variable declarations.
  Document exported declarations and important unexported declarations,
  particularly filesystem helpers and core data structures. Start
  declaration comments with the declaration's name where appropriate.
- Document significant inputs, results, errors, side effects, assumptions,
  and invariants. For filesystem operations, explain descriptor ownership
  and closure, symlink protections, identity and metadata validation,
  and behavior on detected changes or failures.
- Explain important algorithm and accounting decisions near the relevant
  code, including staged hashing, small-file hash reuse, hard-link identity,
  `st_blocks * 512`, retained-copy selection, and checked arithmetic.
- State safety and consistency limitations accurately, including the
  distinction between best-effort validation and a filesystem snapshot.
- Explain unusual test fixtures and controlled race simulations when their
  purpose is not clear from test names and code.
- Keep comments close to the code they describe and update them whenever
  behavior changes. Review documentation for accuracy at every stage.
- Specify how standard Go documentation tooling will be used to inspect
  or render the comments, including important unexported declarations in
  this `main` package. Identify appropriate commands and their purpose;
  do not require exporting internal APIs solely to make them documentable.
  Keep the approach compatible with the project's standard-library-only
  policy and avoid adding a separate documentation framework.

## Deliverable and boundaries

When this assignment is executed, modify only `PLAN.md` to address the
two points above. Do not implement source code, initialize the Go module,
generate code documentation before source exists, or modify other project
documents. Summarize the refinements and the checks performed.
