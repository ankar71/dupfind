// DupFind is a Linux command for identifying duplicate regular files without
// modifying them. The pipeline filters by size, then by a SHA-256 prefix
// hash, and finally by a full hash before reporting duplicates and space estimates.
//
// It reports every discovered hard-link alias, deterministic retained copies,
// and nominal logical/allocated savings. Validation detects observed changes
// without providing a filesystem snapshot; no cleanup is performed.
package main

import "os"

// main connects the process arguments and output streams to run. Exiting only
// after run returns allows deferred cleanup within run to finish first.
func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
