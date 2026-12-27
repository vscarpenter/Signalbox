package main

import (
	"errors"
	"io"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/vscarpenter/Signalbox/internal/clock"
)

// testTime is not in UTC and has leading zeros in its microseconds, and
// testStamp is how a file name shows it.
var testTime = time.Date(2026, 3, 1, 14, 30, 5, 45_999, time.FixedZone("", 2*60*60))

const testStamp = "20260301T123005.000045Z"

// readCounter counts the calls of Read.
type readCounter struct {
	*strings.Reader
	reads int
}

func (r *readCounter) Read(p []byte) (int, error) {
	r.reads++
	return r.Reader.Read(p)
}

func TestRunWithoutRecordDir(t *testing.T) {
	// The reply file is a real one that matches the payload, so only the
	// missing directory can keep the reply back.
	const replyVariable = "SIGNALBOX_RECORD_REPLY=testdata/reply.json"
	for name, environ := range map[string][]string{
		"unset": {replyVariable},
		"empty": {replyVariable, "SIGNALBOX_RECORD_DIR="},
	} {
		t.Run("should_write_nothing_and_exit_zero_when_record_dir_is_"+name, func(t *testing.T) {
			stdin := &readCounter{Reader: strings.NewReader(`{"hook_event_name":"PreToolUse"}`)}
			var stdout strings.Builder

			code := run(nil, environ, stdin, &stdout, clock.NewManual(testTime))

			if code != 0 {
				t.Errorf("exit code = %d, want 0", code)
			}
			if stdout.String() != "" {
				t.Errorf("stdout = %q, want none", stdout.String())
			}
			if stdin.reads != 0 {
				t.Errorf("stdin was read %d times, want 0", stdin.reads)
			}
		})
	}
}

// endCounter counts how often a read reports the end of the input. A terminal
// waits for the person at each of these reads. The field is an io.Reader, so
// that io.Copy finds no WriteTo and has to call Read.
type endCounter struct {
	io.Reader
	ends int
}

func (r *endCounter) Read(p []byte) (int, error) {
	n, err := r.Reader.Read(p)
	if err == io.EOF {
		r.ends++
	}
	return n, err
}

func TestReadPayload(t *testing.T) {
	t.Run("should_read_stdin_to_its_end_once_when_the_payload_is_shorter_than_the_cap", func(t *testing.T) {
		for _, want := range []string{"", `{"hook_event_name":"PreToolUse"}`} {
			stdin := &endCounter{Reader: strings.NewReader(want)}

			payload, size, err := readPayload(stdin)

			if string(payload) != want || size != int64(len(want)) || err != nil {
				t.Errorf("readPayload = %q, %d, %v, want %q, %d and no error", payload, size, err, want, len(want))
			}
			if stdin.ends != 1 {
				t.Errorf("payload %q: stdin was read to its end %d times, want 1", want, stdin.ends)
			}
		}
	})
}

func TestFileStem(t *testing.T) {
	t.Run("should_name_the_utc_time_the_event_and_the_number_when_the_time_has_another_zone", func(t *testing.T) {
		if got, want := fileStem(testTime, "PreToolUse", 12), testStamp+"-PreToolUse-12"; got != want {
			t.Errorf("fileStem = %q, want %q", got, want)
		}
	})
	t.Run("should_keep_the_file_inside_record_dir_when_event_name_has_path_separators", func(t *testing.T) {
		for event, want := range map[string]string{
			"../../etc/passwd":       "etcpasswd",
			"/abs":                   "abs",
			`..\up`:                  "up",
			"..":                     "unknown",
			"a.meta":                 "ameta",
			"nul\x00new\nline space": "nulnewlinespace",
			"Ünï_côde-9":             "n_cde-9",
			strings.Repeat("x", 65):  strings.Repeat("x", 64),
		} {
			got := fileStem(testTime, event, 1)

			if want := testStamp + "-" + want + "-1"; got != want {
				t.Errorf("fileStem(%q) = %q, want %q", event, got, want)
			}
			if dir := filepath.Dir(filepath.Join("/records", got+".json")); dir != "/records" {
				t.Errorf("event %q puts the file in %s", event, dir)
			}
		}
	})
	t.Run("should_keep_the_event_name_when_64_characters_that_are_dropped_come_first", func(t *testing.T) {
		event := strings.Repeat("/", 64) + "PreToolUse"
		if got, want := fileStem(testTime, event, 1), testStamp+"-PreToolUse-1"; got != want {
			t.Errorf("fileStem(%q) = %q, want %q", event, got, want)
		}
	})
}

// brokenFile is a new file of which the steps with an error fail.
type brokenFile struct {
	chmodErr, writeErr, closeErr error

	mode   fs.FileMode
	text   string
	closed bool
}

func (f *brokenFile) Chmod(mode fs.FileMode) error {
	f.mode = mode
	return f.chmodErr
}

func (f *brokenFile) Write(p []byte) (int, error) {
	f.text += string(p)
	return len(p), f.writeErr
}

func (f *brokenFile) Close() error {
	f.closed = true
	return f.closeErr
}

func TestFill(t *testing.T) {
	broken := errors.New("broken")
	for _, tt := range []struct {
		name     string
		file     brokenFile
		wantText string
		wantErr  error
	}{
		{"should_write_the_data_when_no_step_fails", brokenFile{}, "data", nil},
		{"should_write_nothing_when_the_mode_cannot_be_set", brokenFile{chmodErr: broken}, "", broken},
		{"should_report_the_error_when_the_data_cannot_be_written", brokenFile{writeErr: broken}, "data", broken},
		{"should_report_the_error_when_the_file_cannot_be_closed", brokenFile{closeErr: broken}, "data", broken},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := fill(&tt.file, []byte("data"))

			if !errors.Is(err, tt.wantErr) {
				t.Errorf("error = %v, want %v", err, tt.wantErr)
			}
			if tt.file.text != tt.wantText {
				t.Errorf("written = %q, want %q", tt.file.text, tt.wantText)
			}
			if tt.file.mode != 0o600 || !tt.file.closed {
				t.Errorf("mode = %v, closed = %t, want -rw------- and true", tt.file.mode, tt.file.closed)
			}
		})
	}
}
