//go:build integration

package proc

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// helperArg as the first argument makes the test binary act as a program that
// Run starts. An environment variable cannot say so: no child would get it.
const helperArg = "signalbox-proc-helper"

func TestMain(m *testing.M) {
	if len(os.Args) > 2 && os.Args[1] == helperArg {
		// syscall.Exit and not os.Exit: with the race detector the second one
		// can wait for a second first.
		syscall.Exit(helper(os.Args[2], os.Args[3:]))
	}
	os.Exit(m.Run())
}

// helper is the program. It returns the exit status.
func helper(mode string, args []string) int {
	switch mode {
	case "environment":
		fmt.Println(strings.Join(os.Environ(), "\n"))
	case "fail":
		fmt.Print("an answer")
		fmt.Fprint(os.Stderr, "a complaint")
		return 3
	case "directory":
		dir, err := os.Getwd()
		fmt.Printf("%s, error %v", dir, err)
	case "stop":
		syscall.Kill(os.Getpid(), syscall.SIGSTOP)
		// Another thread can take the signal, and this one then runs on for a
		// moment. It must not end the process.
		return connect(args[0], args[1])
	case "stdin":
		input, err := io.ReadAll(os.Stdin)
		fmt.Printf("%d bytes, error %v, null device %t", len(input), err, stdinIsNull())
	case "write":
		return write(args[0], args[1])
	case "write and connect":
		if failed := write(args[2], strconv.Itoa(len(pattern))); failed != 0 {
			return failed
		}
		return connect(args[0], args[1])
	case "connect":
		return connect(args[0], args[1])
	case "parent":
		return parent(args[0], args[1], args[2])
	default:
		return 99
	}
	return 0
}

func stdinIsNull() bool {
	null, nullErr := os.Stat(os.DevNull)
	stdin, stdinErr := os.Stdin.Stat()
	return nullErr == nil && stdinErr == nil && os.SameFile(null, stdin)
}

// pattern is what the write mode repeats, so that a test sees lost bytes.
const pattern = "0123456789"

// write writes count bytes to one of the two outputs, or never stops.
func write(output, count string) int {
	to := map[string]*os.File{"stdout": os.Stdout, "stderr": os.Stderr}[output]
	if count == "endless" {
		for {
			if _, err := to.WriteString(strings.Repeat(pattern, 1000)); err != nil {
				return 5
			}
		}
	}
	n, err := strconv.Atoi(count)
	if err != nil {
		return 6
	}
	if _, err := to.WriteString(strings.Repeat(pattern, n/len(pattern)+1)[:n]); err != nil {
		return 5
	}
	return 0
}

// connect tells the test at address that a process of this name runs, and
// waits until the test hangs up. The end of the test process hangs up too, so
// no helper outlives a failed test. A SIGTERM does not end it.
func connect(address, name string) int {
	signal.Ignore(syscall.SIGTERM)
	connection, err := net.Dial("tcp", address)
	if err != nil {
		return 7
	}
	fmt.Fprintln(connection, name)
	connection.Read(make([]byte, 1))
	return 0
}

// parent starts a grandchild, prints the pattern, does what connect does and
// ends with status. The kind says whether the grandchild stays in the process
// group, and whether it holds the outputs of its parent open.
func parent(address, kind, status string) int {
	exe, err := os.Executable()
	if err != nil {
		return 8
	}
	grandchild := exec.Command(exe, helperArg, "connect", address, "grandchild")
	if kind != "quiet" {
		grandchild.Stdout, grandchild.Stderr = os.Stdout, os.Stderr
	}
	grandchild.SysProcAttr = &syscall.SysProcAttr{Setsid: kind == "escaped"}
	if err := grandchild.Start(); err != nil {
		return 9
	}
	fmt.Print(pattern)
	if failed := connect(address, "child"); failed != 0 {
		return failed
	}
	n, _ := strconv.Atoi(status)
	return n
}

// helperSpec is a call of the helper program.
func helperSpec(t *testing.T, args ...string) Spec {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("find the test binary: %v", err)
	}
	return Spec{
		Method: "probe", Tool: Git, Path: exe, Args: append([]string{helperArg}, args...), Dir: t.TempDir(),
		Timeout: time.Minute, MaxStdout: 1 << 16, MaxStderr: 1 << 16,
	}
}

// patience is how long a test waits for something that comes at once unless
// the test fails.
const patience = 20 * time.Second

// family is the test's end of the connections of its helper processes.
type family struct {
	listener *net.TCPListener
	members  map[string]net.Conn
}

func newFamily(t *testing.T) *family {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	f := &family{listener.(*net.TCPListener), map[string]net.Conn{}}
	t.Cleanup(func() {
		listener.Close()
		for name := range f.members {
			f.hangUp(name)
		}
	})
	return f
}

func (f *family) address() string { return f.listener.Addr().String() }

// await returns once the named processes run.
func (f *family) await(t *testing.T, names ...string) {
	t.Helper()
	f.listener.SetDeadline(time.Now().Add(patience))
	for range names {
		connection, err := f.listener.Accept()
		if err != nil {
			t.Fatalf("wait for the processes %q, of which %d run: %v", names, len(f.members), err)
		}
		name, err := bufio.NewReader(connection).ReadString('\n')
		if err != nil {
			t.Fatalf("read the name of a process: %v", err)
		}
		f.members[strings.TrimSpace(name)] = connection
	}
	for _, name := range names {
		if f.members[name] == nil {
			t.Fatalf("the processes are %v, want %q", f.members, names)
		}
	}
}

// hangUp lets the named process end by itself.
func (f *family) hangUp(name string) { f.members[name].Close() }

// checkGone fails the test unless the named process has ended or ends now.
// The kernel closes the connections of a process when it ends.
func (f *family) checkGone(t *testing.T, name string) {
	t.Helper()
	f.members[name].SetReadDeadline(time.Now().Add(patience))
	_, err := f.members[name].Read(make([]byte, 1))
	if err == nil || errors.Is(err, os.ErrDeadlineExceeded) {
		t.Errorf("the %s still runs after the call", name)
	}
}

// endingContext ends when the test says so, with the error that the test
// chose. So a deadline can pass at a moment that does not depend on the speed
// of the machine.
type endingContext struct {
	context.Context
	done  chan struct{}
	cause error
}

func newEndingContext(t *testing.T, cause error) *endingContext {
	return &endingContext{t.Context(), make(chan struct{}), cause}
}

func (c *endingContext) end() { close(c.done) }

func (c *endingContext) Done() <-chan struct{} { return c.done }

func (c *endingContext) Err() error {
	select {
	case <-c.done:
		return c.cause
	default:
		return nil
	}
}
