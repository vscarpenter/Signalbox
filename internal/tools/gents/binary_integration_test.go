//go:build integration

package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestBinary runs the built program on copies of the committed file. The exit
// status is all that "make gen-check" goes by, and the unit tests never call main.
func TestBinary(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "gents")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	content, err := os.ReadFile("../../../web/src/types/api.ts")
	if err != nil {
		t.Fatal(err)
	}
	committed := string(content)

	t.Run("should_exit_0_when_the_file_is_up_to_date", func(t *testing.T) {
		if status, output := checkCopy(t, bin, committed); status != 0 || output != "" {
			t.Errorf("exit status %d, output %q, want 0 and none", status, output)
		}
	})
	t.Run("should_exit_1_when_the_file_is_out_of_date", func(t *testing.T) {
		status, output := checkCopy(t, bin, committed+"one line more\n")
		if status != 1 {
			t.Errorf("exit status %d, want 1", status)
		}
		wantParts(t, output, `"one line more"`, `run "make gen"`)
	})
}

// checkCopy runs the program with -check on a new file that holds content. It
// returns the exit status and all output.
func checkCopy(t *testing.T, bin, content string) (int, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "api.ts")
	writeFile(t, path, content)
	cmd := exec.Command(bin, "-check", path)
	output, err := cmd.CombinedOutput()
	// A status other than 0 arrives as an *exec.ExitError. After any other error the program did not run.
	if _, ok := errors.AsType[*exec.ExitError](err); err != nil && !ok {
		t.Fatal(err)
	}
	return cmd.ProcessState.ExitCode(), string(output)
}
