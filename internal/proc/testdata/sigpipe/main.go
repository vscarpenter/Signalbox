// Command sigpipe writes to a pipe that nobody reads and ends as a program in
// C would: by SIGPIPE if it was started with the default action of that signal,
// and with status 3 if it was started with the signal ignored.
//
// A Go program does not do that by itself. The runtime takes the signal over
// at its start, whatever the action was, but it keeps what it found. The test
// builds this program with -checklinkname=0, because the linker otherwise
// refuses to give that variable to another package.
package main

import (
	"os"
	"os/signal"
	"syscall"
	_ "unsafe" // for go:linkname
)

// found holds, for each signal, the handler from before the runtime started.
//
//go:linkname found runtime.fwdSig
var found [65]uintptr

// ignored is SIG_IGN, on Linux and on macOS.
const ignored = 1

func main() {
	if found[syscall.SIGPIPE] == ignored {
		signal.Ignore(syscall.SIGPIPE)
	}
	// With 0 and 1 free, the new pipe gets them: 0 to read from and 1 to write
	// to. The runtime ends a program by SIGPIPE only for standard output and
	// standard error.
	syscall.Close(0)
	syscall.Close(1)
	var pipe [2]int
	if err := syscall.Pipe(pipe[:]); err != nil || pipe != [2]int{0, 1} {
		os.Exit(4)
	}
	syscall.Close(0)
	if _, err := os.Stdout.WriteString("to nobody"); err != nil {
		os.Exit(3)
	}
}
