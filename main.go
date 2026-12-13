// DupFind is a Linux command for identifying duplicate regular files without
// modifying them. The planned pipeline filters by size, then by a SHA-256 prefix
// hash, and finally by a full hash before reporting duplicates and space estimates.
//
// This development version implements command-line parsing, help, and safe root
// validation. Accessible roots still receive an explicit development failure;
// directory traversal and file comparison are not implemented yet.
package main

import "os"

// main connects the process arguments and output streams to run. Exiting only
// after run returns allows deferred cleanup within run to finish first.
func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
