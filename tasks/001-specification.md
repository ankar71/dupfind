We are developing DupFind, a standalone Linux
command-line utility written in Go.

Create a project specification in a file named SPEC.md
in the root of the current repository.

The initial version (v0.1) must satisfy the following
requirements:

- Accept a directory as a command-line argument.
- Recursively scan its subdirectories.
- Identify files with identical contents regardless
  of their filenames.
- Group duplicate files together.
- Report their full paths and file sizes.
- Calculate potentially recoverable disk space.
- Never modify, move or delete scanned files.
- Use only the Go standard library.
- Operate entirely offline.
- Handle inaccessible files and directories gracefully.
- Do not follow symbolic links.
- Do not count hard links to the same underlying file
  as separate copies.

Organize the specification into the following sections:

1. Project overview
2. Functional requirements
3. Non-functional requirements
4. Command-line interface
5. Expected output with an example
6. Error handling
7. Edge cases
8. Acceptance criteria
9. Features excluded from version 0.1
10. Open questions and design decisions

Use numbered requirements so that we can refer to them
during development and testing.

Identify ambiguities in my requirements and document
them as open questions rather than silently making
decisions on my behalf.

Keep the specification concise and technically precise.

Create only SPEC.md.

Do not implement any source code.
Do not initialize a Go module.
Do not modify Git configuration.
Do not stage or commit anything.
