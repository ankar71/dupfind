package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// usage describes the currently supported argument grammar.
const usage = `Usage: dupfind [-b | --bytes] [--] <directory>
       dupfind -h | --help
       dupfind -v | --version

Find duplicate regular files without modifying them.

Supply exactly one directory. Use -- before a directory beginning with a hyphen.
Sizes use IEC units by default. Use -b or --bytes before the directory for exact bytes.
Byte options may repeat and must precede --; options after the directory are invalid.
Use -h or --help alone to show this help.
Use -v or --version alone to show the application version.
`

// cliAction distinguishes scanning from standalone informational requests.
type cliAction uint8

const (
	actionScan cliAction = iota
	actionHelp
	actionVersion
)

// cliOptions preserves the directory verbatim; filesystem validation, including
// checks before path cleaning, belongs to root opening rather than parsing.
type cliOptions struct {
	action    cliAction
	directory string
	bytes     bool // Select exact legacy byte presentation; accounting is always bytes.
}

// parseArgs accepts byte options before one directory (and an optional --), or
// standalone help/version. Repeated byte aliases are idempotent. After -- the
// directory is literal; no options may follow a directory. Syntax errors quote
// arguments for safe diagnostic output.
func parseArgs(args []string) (cliOptions, error) {
	if len(args) == 1 {
		switch args[0] {
		case "-h", "--help":
			return cliOptions{action: actionHelp}, nil
		case "-v", "--version":
			return cliOptions{action: actionVersion}, nil
		}
	}
	options := cliOptions{}
	for len(args) > 0 && (args[0] == "-b" || args[0] == "--bytes") {
		options.bytes = true
		args = args[1:]
	}
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	} else {
		for _, arg := range args {
			if strings.HasPrefix(arg, "-") {
				return cliOptions{}, fmt.Errorf("unexpected option %s; use help/version alone, byte options before the directory, or -- before a directory", strconv.Quote(arg))
			}
		}
	}
	if len(args) != 1 {
		return cliOptions{}, fmt.Errorf("expected exactly one directory; got %d arguments", len(args))
	}
	options.directory = args[0]
	return options, nil
}

// run handles arguments excluding the executable name and returns an exit status.
// Help/version write to stdout and return 0; syntax errors write a diagnostic and
// usage to stderr and return 2. Invalid roots return 2 without usage; inaccessible
// roots return 1. Complete scans return 0 regardless of duplicate findings;
// incomplete scans and operational failures return 1.
// Output failures also return 1, including failures while reporting syntax errors.
//
// The caller owns both writers; run never closes them. Filesystem access is read
// only, with ordinary kernel atime updates permitted. run never exits the process.
func run(args []string, stdout, stderr io.Writer) int {
	options, err := parseArgs(args)
	if err != nil {
		if _, writeErr := fmt.Fprintf(stderr, "dupfind: %v\n%s", err, usage); writeErr != nil {
			return 1
		}
		return 2
	}
	if options.action != actionScan {
		text, operation := usage, "help"
		if options.action == actionVersion {
			text, operation = "dupfind "+version+"\n", "version"
		}
		n, err := io.WriteString(stdout, text)
		if err == nil && n != len(text) {
			err = io.ErrShortWrite
		}
		if err != nil {
			if _, diagnosticErr := fmt.Fprintf(stderr, "dupfind: write %s: %v\n", operation, err); diagnosticErr != nil {
				// No further diagnostic is possible when stderr also fails.
				return 1
			}
			return 1
		}
		return 0
	}

	root, absolute, err := openRoot(options.directory)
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
	if err := writeReport(stdout, r, options.bytes); err != nil {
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
