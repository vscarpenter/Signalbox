//go:build integration

package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestBinary runs the real binary, because only a real process shows its exit
// status and what reaches the real stdout and stderr. The exit codes are
// numbers here: Claude Code reads 2 from a hook as "block".
func TestBinary(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "hookrecorder")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	const wantStdout = "{\"decision\": \"<deny>\"}\r\n\u00e9 no final newline"
	reply := filepath.Join(t.TempDir(), "reply.json")
	writeFile(t, reply, `{"event":"PreToolUse","stdout":"{\"decision\": \"<deny>\"}\r\n\u00e9 no final newline","exit_code":2}`)

	t.Run("should_emit_prepared_reply_and_exit_code_when_reply_file_matches_event", func(t *testing.T) {
		dir := t.TempDir()
		var stdout, stderr bytes.Buffer
		cmd := recorderCommand(t, bin, append(recordInto(dir), "SIGNALBOX_RECORD_REPLY="+reply))
		cmd.Stdout, cmd.Stderr = &stdout, &stderr

		if code := exitCode(t, cmd); code != 2 {
			t.Errorf("exit code = %d, want 2", code)
		}
		if stdout.String() != wantStdout {
			t.Errorf("stdout = %q, want %q", stdout.String(), wantStdout)
		}
		if stderr.String() != "" {
			t.Errorf("stderr = %q, want none", stderr.String())
		}
		names := fileNames(t, dir)
		if len(names) != 2 {
			t.Fatalf("files = %q, want a payload and a sidecar", names)
		}
		if got := readFile(t, dir, names[0]); got != preToolUse {
			t.Errorf("recorded payload = %q, want %q", got, preToolUse)
		}
		wantFields(t, readSidecar(t, dir), map[string]any{"arguments": []any{"argument"}, "reply": "used", "exit_code": 2.0})
	})
	t.Run("should_print_nothing_and_exit_zero_when_record_dir_is_unset", func(t *testing.T) {
		out := &bytes.Buffer{}
		cmd := recorderCommand(t, bin, []string{"SIGNALBOX_RECORD_REPLY=" + reply})
		cmd.Stdout, cmd.Stderr = out, out

		if code := exitCode(t, cmd); code != 0 || out.Len() != 0 {
			t.Errorf("exit code = %d, output = %q, want 0 and none", code, out)
		}
	})
	t.Run("should_leave_a_payload_without_a_sidecar_when_it_can_only_be_written_in_part", func(t *testing.T) {
		dir := t.TempDir()
		out := &bytes.Buffer{}
		payload := `{"hook_event_name":"PreToolUse","x":"` + strings.Repeat("x", 5000) + `"}`
		// No file can grow over one block of 512 or 1024 bytes. The sidecar of
		// this call is smaller, so that only the payload can fail.
		cmd := recorderCommand(t, "sh", append(recordInto(dir), "SIGNALBOX_RECORD_REPLY="+reply))
		cmd.Args = []string{"sh", "-c", `ulimit -f 1 && exec "$0"`, bin}
		cmd.Stdin, cmd.Stdout, cmd.Stderr = strings.NewReader(payload), out, out

		if code := exitCode(t, cmd); code != 0 || out.Len() != 0 {
			t.Errorf("exit code = %d, output = %q, want 0 and none", code, out)
		}
		names := fileNames(t, dir)
		if len(names) != 1 || strings.HasSuffix(names[0], ".meta.json") {
			t.Fatalf("files = %q, want a payload and no sidecar", names)
		}
		if got := readFile(t, dir, names[0]); got == "" || len(got) >= len(payload) || !strings.HasPrefix(payload, got) {
			t.Errorf("recorded %d bytes, want the first part of %d", len(got), len(payload))
		}
	})
	t.Run("should_record_and_stay_silent_when_the_reply_file_is_a_fifo", func(t *testing.T) {
		dir := t.TempDir()
		fifo := filepath.Join(t.TempDir(), "reply.fifo")
		if err := syscall.Mkfifo(fifo, 0o600); err != nil {
			t.Fatal(err)
		}
		// Nobody writes to the FIFO, so a recorder that opens it hangs.
		out := &bytes.Buffer{}
		cmd := recorderCommand(t, bin, append(recordInto(dir), "SIGNALBOX_RECORD_REPLY="+fifo))
		cmd.Stdout, cmd.Stderr = out, out

		if code := exitCode(t, cmd); code != 0 || out.Len() != 0 {
			t.Errorf("exit code = %d, output = %q, want 0 and none", code, out)
		}
		wantFields(t, readSidecar(t, dir), map[string]any{"reply": "ignored: the reply file cannot be read"})
	})
	t.Run("should_exit_zero_when_stdout_is_a_broken_pipe", func(t *testing.T) {
		// Left alone, the Go runtime ends a process with SIGPIPE when it
		// writes to such a stdout, and ExitCode is then -1.
		reader, writer, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		defer writer.Close()
		if err := reader.Close(); err != nil {
			t.Fatal(err)
		}
		cmd := recorderCommand(t, bin, append(recordInto(t.TempDir()), "SIGNALBOX_RECORD_REPLY="+reply))
		cmd.Stdout = writer

		if code := exitCode(t, cmd); code != 0 {
			t.Errorf("exit code = %d, want 0", code)
		}
	})
}

// recorderCommand is one hook call. It sees no variable outside environ, and
// it is killed when it hangs.
func recorderCommand(t *testing.T, bin string, environ []string) *exec.Cmd {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, bin, "argument")
	cmd.Env = environ
	cmd.Stdin = strings.NewReader(preToolUse)
	return cmd
}

// exitCode runs cmd and returns its exit status, or -1 when a signal ended
// it.
func exitCode(t *testing.T, cmd *exec.Cmd) int {
	t.Helper()
	var exitErr *exec.ExitError
	if err := cmd.Run(); err != nil && !errors.As(err, &exitErr) {
		t.Fatalf("run %q: %v", cmd.Args, err)
	}
	return cmd.ProcessState.ExitCode()
}
