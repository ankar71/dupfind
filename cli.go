package main

import (
	"fmt"
	"io"
)

// usage describes the intended invocation and the current development limit.
const usage = `Usage: dupfind [--] <directory>
       dupfind -h | --help

Find duplicate regular files without modifying them.

Development build: scanning is not implemented yet.
`

// run handles arguments excluding the executable name and returns an exit status.
// Sole-argument help writes usage to stdout and returns 0. Until later stages add
// argument validation and scanning, all other input writes a development-only
// diagnostic to stderr and returns 1. Output failures also return 1.
//
// The caller owns both writers; run never closes them. It does not access the
// filesystem or exit the process, allowing tests to supply in-memory writers.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		if _, err := io.WriteString(stdout, usage); err != nil {
			if _, diagnosticErr := fmt.Fprintf(stderr, "dupfind: write help: %v\n", err); diagnosticErr != nil {
				// No further diagnostic is possible when stderr also fails.
				return 1
			}
			return 1
		}
		return 0
	}

	if _, err := io.WriteString(stderr, "dupfind: development build: scanning is not implemented yet\n"); err != nil {
		return 1
	}
	return 1
}
