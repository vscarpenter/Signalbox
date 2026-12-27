// Package cli is the signalbox command line.
//
// Run returns the process exit code instead of exiting, and this package is
// the only place that picks one. Left alone, the flag package exits with
// status 2 on a bad flag, and so does the Go runtime on a panic.
//
// One kind of failure stays out of reach. A fatal error of the Go runtime,
// such as a malformed GOMEMLIMIT or memory that runs out, ends the process
// with status 2. It cannot be recovered, and it can strike before main runs.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/vscarpenter/Signalbox/internal/buildinfo"
)

// The exit codes that Run returns.
//
// 2 is reserved and never returned. Claude Code reads exit status 2 from a
// hook as "block", so a usage error or a crash must not produce it.
const (
	ExitOK      = 0
	ExitFailure = 1
)

// command is one entry in the command table.
type command struct {
	name    string
	summary string // one line, shown in the usage text
	run     func(args []string, stdout, stderr io.Writer) int
}

// commands returns the command table, in the order the usage text lists it.
//
// It is a function and not a package variable because help prints the table
// that lists it, and the compiler rejects a variable that refers to itself
// as an initialization cycle.
func commands() []command {
	return []command{
		{name: "version", summary: "Print the version", run: runVersion},
		{name: "help", summary: "Show this help", run: runHelp},
	}
}

// Run executes the command that args names and returns the process exit
// code, ExitOK or ExitFailure. args are the arguments after the program name.
// main passes them in and exits with the result.
func Run(args []string, stdout, stderr io.Writer) int {
	return run(args, stdout, stderr, commands())
}

// run is Run with the command table as a parameter, so that a test can
// dispatch to a command of its own.
func run(args []string, stdout, stderr io.Writer, cmds []command) (code int) {
	// Left alone, a panic makes the Go runtime print a stack trace and exit
	// with status 2. recover only sees a panic on this goroutine: a command
	// that starts another goroutine has to recover there as well.
	defer func() {
		if r := recover(); r != nil {
			// A panic value can span lines. strings.Fields folds it onto one.
			msg := strings.Join(strings.Fields(fmt.Sprint(r)), " ")
			code = failf(stderr, "signalbox: internal error: %s\n", msg)
		}
	}()

	if len(args) == 0 {
		return failf(stderr, "%s", usage(cmds))
	}
	name, rest := args[0], args[1:]
	if name == "-h" || name == "--help" {
		return emit(stdout, stderr, usage(cmds))
	}
	for _, cmd := range cmds {
		if cmd.name == name {
			return exitCode(cmd.run(rest, stdout, stderr))
		}
	}
	return failf(stderr, "signalbox: unknown command %q\nRun \"signalbox help\" for usage.\n", name)
}

// exitCode turns what a command returned into one of the two codes that Run
// may return, so that the rule does not rest on every command keeping it.
// Claude Code would read a returned 2 as "block". And the operating system
// keeps only the low eight bits of an exit status, so a returned 256 would
// reach the caller as 0.
func exitCode(returned int) int {
	if returned == ExitOK {
		return ExitOK
	}
	return ExitFailure
}

// usageFormat is the usage text. %s stands for the list of commands.
const usageFormat = `Signalbox: mission control for your AI swarms.

Usage:
  signalbox <command> [flags]

Commands:
%s
Run "signalbox <command> -h" for a command's flags.
`

// usage returns the usage text. The list of commands comes from cmds, so the
// text cannot drift from the table.
func usage(cmds []command) string {
	width := 0
	for _, cmd := range cmds {
		width = max(width, len(cmd.name))
	}
	list := ""
	for _, cmd := range cmds {
		list += fmt.Sprintf("  %-*s   %s\n", width, cmd.name, cmd.summary)
	}
	return fmt.Sprintf(usageFormat, list)
}

func runVersion(args []string, stdout, stderr io.Writer) int {
	if code, done := parseArgs("version", args, stdout, stderr); done {
		return code
	}
	return emit(stdout, stderr, "signalbox "+buildinfo.Version+"\n")
}

func runHelp(args []string, stdout, stderr io.Writer) int {
	if code, done := parseArgs("help", args, stdout, stderr); done {
		return code
	}
	return emit(stdout, stderr, usage(commands()))
}

// parseArgs parses the arguments of the command called name. No command takes
// a flag of its own or a positional argument, so anything but -h or --help is
// a usage error.
//
// done reports that the command is over and must return code: ExitOK after -h
// or --help, ExitFailure after a usage error.
func parseArgs(name string, args []string, stdout, stderr io.Writer) (code int, done bool) {
	// ContinueOnError, because with ExitOnError the flag package itself calls
	// os.Exit(2) on a bad flag.
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	// The flag package would also print the error and a usage text of its own.
	// Discarding those leaves one message for each error: the one written here.
	fs.SetOutput(io.Discard)

	err := fs.Parse(args)
	switch {
	case errors.Is(err, flag.ErrHelp):
		return emit(stdout, stderr, "Usage:\n  signalbox "+name+"\n"), true
	case err != nil:
		// The flag package copies the argument into its error as it is.
		return failf(stderr, "signalbox %s: %s\n", name, escape(err.Error())), true
	case fs.NArg() > 0:
		return failf(stderr, "signalbox %s: unexpected argument %q\n", name, fs.Arg(0)), true
	}
	return ExitOK, false
}

// escape returns s as it reads inside a Go string literal, without the quotes
// around it. An argument that is echoed in an error can then neither split
// the error into several lines nor send an escape sequence to the terminal: a
// newline comes out as \n and an escape character as \x1b. Printable text
// stays as it is, except that a double quote and a backslash get a backslash
// in front.
func escape(s string) string {
	quoted := strconv.Quote(s)
	return quoted[1 : len(quoted)-1]
}

// emit writes the result of a command to stdout and returns its exit code. A
// result that cannot be written is a failure, so that a caller never reads
// exit status 0 next to missing output.
func emit(stdout, stderr io.Writer, text string) int {
	if _, err := io.WriteString(stdout, text); err != nil {
		return failf(stderr, "signalbox: cannot write to stdout: %v\n", err)
	}
	return ExitOK
}

// failf writes an error message to stderr and returns ExitFailure.
func failf(stderr io.Writer, format string, args ...any) int {
	// The write error is ignored on purpose. Stderr is where a failure is
	// reported, so when stderr itself fails there is nowhere left to say so.
	_, _ = fmt.Fprintf(stderr, format, args...)
	return ExitFailure
}
