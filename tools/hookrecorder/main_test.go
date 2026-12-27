package main

import (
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
}
