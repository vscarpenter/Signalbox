//go:build integration

package datadir_test

import (
	"bufio"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/vscarpenter/Signalbox/internal/clock"
	"github.com/vscarpenter/Signalbox/internal/datadir"
	"github.com/vscarpenter/Signalbox/internal/testutil/homeguard"
)

// childEnv, when set, tells TestLockBetweenProcesses that it is the child half.
// Its value is the data directory that the child opens, or childOpensNothing.
const (
	childEnv          = "SIGNALBOX_TEST_DATADIR_CHILD"
	childOpensNothing = "none"
	childIsReady      = "ready"
)

// TestLockBetweenProcesses runs its own test binary a second time as another
// process. The child ends when the test kills it, or when the test has gone.
func TestLockBetweenProcesses(t *testing.T) {
	if path := os.Getenv(childEnv); path != "" {
		runChild(t, path)
		return
	}

	t.Run("should_free_the_lock_when_the_daemon_is_killed", func(t *testing.T) {
		path := filepath.Join(homeguard.New(t), "signalbox")
		kill := startChild(t, path)
		_, err := datadir.Open(path, clock.NewManual(startTime))
		wantLockHeld(t, err, path)

		kill()
		wantNames(t, path, "runtime.json", "signalbox.lock")
		openDir(t, path)
		wantNames(t, path, "signalbox.lock")
	})

	t.Run("should_not_leave_the_lock_with_a_child_when_the_daemon_closes", func(t *testing.T) {
		path := filepath.Join(homeguard.New(t), "signalbox")
		dir := openDir(t, path)
		startChild(t, childOpensNothing)
		if err := dir.Close(); err != nil {
			t.Fatal(err)
		}
		openDir(t, path) // the child still runs
	})
}

// runChild opens the directory as a daemon does and then waits for its end.
func runChild(t *testing.T, path string) {
	if path != childOpensNothing {
		dir, err := datadir.Open(path, clock.System())
		if err != nil {
			t.Fatal(err)
		}
		defer dir.Close()
		writeRuntime(t, dir, address)
	}
	_, _ = os.Stdout.WriteString(childIsReady + "\n")
	_, _ = io.Copy(io.Discard, os.Stdin) // ends when the parent does
}

// childCommand returns the command that runs one test of this test binary in a
// process of its own, with setting in its environment. The child gets no other
// flag of this process, so it does not write the log that go test asks for.
func childCommand(t *testing.T, test, setting string) *exec.Cmd {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, "-test.run=^"+test+"$")
	cmd.Env = append(os.Environ(), setting)
	return cmd
}

// startChild returns when the child is ready. kill ends it, and so does the end
// of the test.
func startChild(t *testing.T, path string) (kill func()) {
	t.Helper()
	cmd := childCommand(t, "TestLockBetweenProcesses", childEnv+"="+path)
	cmd.Stderr = os.Stderr
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	kill = func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait() // it was killed, so it always reports an error
		_ = stdin.Close()
	}
	t.Cleanup(kill)
	if line, err := bufio.NewReader(stdout).ReadString('\n'); line != childIsReady+"\n" {
		t.Fatalf("the child printed %q, %v; want %q", line, err, childIsReady)
	}
	return kill
}
