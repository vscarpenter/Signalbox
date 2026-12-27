// Command signalbox is the Signalbox command line.
package main

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/vscarpenter/Signalbox/internal/cli"
)

func main() {
	// Left alone, the Go runtime ends the process with SIGPIPE when a write to
	// stdout or stderr finds that the reader has gone, so no exit status is
	// picked at all. Once a program has asked for the signal, the runtime
	// lets that write fail with an error instead, and cli.Run reports it like
	// any other failed write. Asking is all that is needed: nothing reads the
	// channel.
	//
	// Notify and not Ignore, because a child process would inherit an ignored
	// signal, while one that was asked for goes back to its default there.
	signal.Notify(make(chan os.Signal, 1), syscall.SIGPIPE)

	// The only os.Exit call in this program. Everything else returns an exit
	// code instead, so that deferred functions run, tests can call in without
	// ending the test process, and cli.Run is the one place that picks the
	// exit status.
	os.Exit(cli.Run(arguments(os.Args), os.Stdout, os.Stderr))
}

// arguments returns the argument vector without the program name. The
// vector can be empty: a caller may start a program with no arguments at all,
// not even the name, and slicing that would panic here, outside the recover
// in cli.Run, so that the Go runtime would exit with status 2.
func arguments(argv []string) []string {
	if len(argv) < 2 {
		return nil
	}
	return argv[1:]
}
