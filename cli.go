package main

import (
	"fmt"
	"io"
	"strconv"
	"strings"
)

// usage describes the intended invocation and the current development limit.
const usage = `Usage: dupfind [--] <directory>
       dupfind -h | --help

Find duplicate regular files without modifying them.

Supply exactly one directory. Use -- before a directory beginning with a hyphen.
Use -h or --help alone to show this help.

Development build: scanning is not implemented yet.
`

// parseArgs accepts one directory, optionally preceded by --, or sole-argument
// help. Help returns an empty directory and help=true; syntax errors return an
// error with any argument quoted for safe diagnostic output. Directory strings
// are preserved verbatim: filesystem validation, including checks before path
// cleaning, belongs to the root-opening stage, not this parser.
func parseArgs(args []string) (directory string, help bool, err error) {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		return "", true, nil
	}
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	} else {
		for _, arg := range args {
			if strings.HasPrefix(arg, "-") {
				return "", false, fmt.Errorf("unexpected option %s; use -h or --help alone, or -- before a directory", strconv.Quote(arg))
			}
		}
	}
	if len(args) != 1 {
		return "", false, fmt.Errorf("expected exactly one directory; got %d arguments", len(args))
	}
	return args[0], false, nil
}

// run handles arguments excluding the executable name and returns an exit status.
// Help writes usage to stdout and returns 0; syntax errors write a diagnostic and
// usage to stderr and return 2. Invalid roots return 2 without usage; inaccessible
// roots return 1. Accessible roots receive a development diagnostic and status 1
// until scanning is implemented.
// Output failures also return 1, including failures while reporting syntax errors.
//
// The caller owns both writers; run never closes them. Root validation opens and
// closes filesystem descriptors, but performs no writes or traversal. run never
// exits the process, allowing tests to supply in-memory writers.
func run(args []string, stdout, stderr io.Writer) int {
	directory, help, err := parseArgs(args)
	if err != nil {
		if _, writeErr := fmt.Fprintf(stderr, "dupfind: %v\n%s", err, usage); writeErr != nil {
			return 1
		}
		return 2
	}
	if help {
		if _, err := io.WriteString(stdout, usage); err != nil {
			if _, diagnosticErr := fmt.Fprintf(stderr, "dupfind: write help: %v\n", err); diagnosticErr != nil {
				// No further diagnostic is possible when stderr also fails.
				return 1
			}
			return 1
		}
		return 0
	}

	root, _, err := openRoot(directory)
	if err != nil {
		if _, writeErr := fmt.Fprintf(stderr, "dupfind: %v\n", err); writeErr != nil {
			return 1
		}
		if invalidRoot(err) {
			return 2
		}
		return 1
	}
	if err := closeFile(root); err != nil {
		if _, writeErr := fmt.Fprintf(stderr, "dupfind: %v\n", err); writeErr != nil {
			return 1
		}
		return 1
	}
	if _, err := io.WriteString(stderr, "dupfind: development build: scanning is not implemented yet\n"); err != nil {
		return 1
	}
	return 1
}
