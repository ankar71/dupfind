package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// usage describes the complete v0.1 argument grammar.
const usage = `Usage: dupfind [--] <directory>
       dupfind -h | --help

Find duplicate regular files without modifying them.

Supply exactly one directory. Use -- before a directory beginning with a hyphen.
Use -h or --help alone to show this help.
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
// roots return 1. Complete scans return 0 regardless of duplicate findings;
// incomplete scans and operational failures return 1.
// Output failures also return 1, including failures while reporting syntax errors.
//
// The caller owns both writers; run never closes them. Filesystem access is read
// only, with ordinary kernel atime updates permitted. run never exits the process.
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

	root, absolute, err := openRoot(directory)
	if err != nil {
		if _, writeErr := fmt.Fprintf(stderr, "dupfind: %v\n", err); writeErr != nil {
			return 1
		}
		if invalidRoot(err) {
			return 2
		}
		return 1
	}
	diagnose := func(err error) error {
		_, writeErr := fmt.Fprintf(stderr, "dupfind: %s\n", safeError(err))
		return writeErr
	}
	r, err := collectReport(root, absolute, diagnose)
	if err != nil {
		if diagnose(err) != nil {
			return 1
		}
		return 1
	}
	if err := writeReport(stdout, r); err != nil {
		if diagnose(fmt.Errorf("write report: %s", safeError(err))) != nil {
			return 1
		}
		return 1
	}
	if r.incomplete {
		return 1
	}
	return 0
}

// collectReport takes ownership of root and closes it before returning to the
// output stage. Fatal failures (including cleanup and arithmetic) produce no
// report; recoverable entry failures preserve validated groups and incomplete state.
func collectReport(root *os.File, absolute string, diagnose func(error) error) (r report, err error) {
	defer func() { err = errors.Join(err, closeFile(root)) }()
	result, err := scanTree(root, absolute, diagnose)
	if err != nil {
		return r, err
	}
	if err = hashCandidates(root, &result, diagnose); err != nil {
		return r, err
	}
	groups, err := validateCandidates(root, &result, diagnose)
	if err != nil {
		return r, err
	}
	return buildReport(groups, result.incomplete)
}
