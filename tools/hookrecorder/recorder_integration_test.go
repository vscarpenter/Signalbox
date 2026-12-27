//go:build integration

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"testing/iotest"

	"github.com/vscarpenter/Signalbox/internal/clock"
)

const (
	preToolUse = `{"hook_event_name":"PreToolUse"}`
	// preToolUseStem is the file stem of the first recording of preToolUse.
	preToolUseStem = testStamp + "-PreToolUse-1"
	matchingReply  = `{"event":"PreToolUse","stdout":"prepared","exit_code":2}`
)

// TestMain stops with a reason when no recording can succeed. Every test that
// expects one would fail otherwise, without a word about the cause.
func TestMain(m *testing.M) {
	if _, err := recordDir(os.TempDir()); err != nil {
		fmt.Fprintf(os.Stderr, "the recorder refuses the temporary directory %s: %v\n"+
			"set TMPDIR to a directory outside every git work tree\n", os.TempDir(), err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}

func TestRecording(t *testing.T) {
	t.Run("should_write_payload_byte_for_byte_when_record_dir_is_set", func(t *testing.T) {
		dir := t.TempDir()
		payload := "{\"text\":\"\xff\xfe-\xc3\",\r\n \"hook_event_name\":\"PreToolUse\"\r\n}"

		mustStaySilent(t, call{environ: recordInto(dir), stdin: payload})

		wantNames(t, dir, preToolUseStem+".json", preToolUseStem+".meta.json")
		if got := readFile(t, dir, preToolUseStem+".json"); got != payload {
			t.Errorf("recorded payload = %q, want %q", got, payload)
		}
	})
	t.Run("should_describe_the_call_in_the_sidecar_when_a_payload_is_recorded", func(t *testing.T) {
		dir := t.TempDir()

		mustStaySilent(t, call{args: []string{"first", "--second"}, environ: recordInto(dir), stdin: preToolUse})

		want := `{
  "arguments": [
    "first",
    "--second"
  ],
  "event": "PreToolUse",
  "event_source": "payload",
  "exit_code": 0,
  "reply": "none: SIGNALBOX_RECORD_REPLY is not set",
  "payload_bytes": 32,
  "truncated": false,
  "claude_variables": [],
  "ai_agent": {
    "set": false,
    "value": ""
  }
}
`
		if got := readFile(t, dir, preToolUseStem+".meta.json"); got != want {
			t.Errorf("sidecar = %s\nwant %s", got, want)
		}
	})
	t.Run("should_record_the_event_of_the_first_argument_when_the_payload_names_none", func(t *testing.T) {
		dir := t.TempDir()

		mustStaySilent(t, call{args: []string{"Stop", "PreToolUse"}, environ: recordInto(dir), stdin: "{}"})

		wantNames(t, dir, testStamp+"-Stop-1.json", testStamp+"-Stop-1.meta.json")
		wantFields(t, readSidecar(t, dir), map[string]any{"event": "Stop", "event_source": "argument"})
	})
	t.Run("should_record_under_event_unknown_when_stdin_is_empty_or_not_json", func(t *testing.T) {
		for _, payload := range []string{
			"", "not json", preToolUse + "{}", `["hook_event_name"]`, "{}",
			`{"hook_event_name":7}`, `{"hook_event_name":""}`, `{"Hook_Event_Name":"Stop"}`,
		} {
			dir := t.TempDir()

			mustStaySilent(t, call{environ: recordInto(dir), stdin: payload})

			wantNames(t, dir, testStamp+"-unknown-1.json", testStamp+"-unknown-1.meta.json")
			if got := readFile(t, dir, testStamp+"-unknown-1.json"); got != payload {
				t.Errorf("recorded payload = %q, want %q", got, payload)
			}
			wantFields(t, readSidecar(t, dir), map[string]any{
				"arguments": []any{}, "event": "unknown", "event_source": "none",
			})
		}
	})
	t.Run("should_record_under_event_unknown_when_the_first_argument_is_empty", func(t *testing.T) {
		dir := t.TempDir()

		mustStaySilent(t, call{args: []string{""}, environ: recordInto(dir), stdin: "{}"})

		wantFields(t, readSidecar(t, dir), map[string]any{"event": "unknown", "event_source": "none"})
	})
	t.Run("should_cut_the_payload_and_say_so_when_it_is_longer_than_the_cap", func(t *testing.T) {
		for _, extra := range []int{0, 1000} {
			dir := t.TempDir()
			stdin := strings.NewReader(strings.Repeat("x", maxPayload+extra))

			run(nil, recordInto(dir), stdin, io.Discard, clock.NewManual(testTime))

			if got := len(readFile(t, dir, testStamp+"-unknown-1.json")); got != 32<<20 {
				t.Errorf("recorded %d bytes, want 32 MiB", got)
			}
			if stdin.Len() != 0 {
				t.Errorf("%d bytes of stdin were not read", stdin.Len())
			}
			wantFields(t, readSidecar(t, dir), map[string]any{
				"payload_bytes": float64(maxPayload + extra), "truncated": extra > 0,
			})
		}
	})
	t.Run("should_mark_the_payload_truncated_when_it_is_one_byte_longer_than_the_cap", func(t *testing.T) {
		for size, want := range map[int]bool{maxPayload: false, maxPayload + 1: true} {
			dir := t.TempDir()
			stdin := &endCounter{Reader: strings.NewReader(strings.Repeat("x", size))}

			run(nil, recordInto(dir), stdin, io.Discard, clock.NewManual(testTime))

			wantFields(t, readSidecar(t, dir), map[string]any{"payload_bytes": float64(size), "truncated": want})
			if stdin.ends != 1 {
				t.Errorf("%d bytes: stdin was read to its end %d times, want 1", size, stdin.ends)
			}
		}
	})
}

func TestRecordedFiles(t *testing.T) {
	t.Run("should_create_files_with_mode_0600_when_umask_is_permissive", func(t *testing.T) {
		for _, umask := range []int{0, 0o777} {
			dir := t.TempDir()
			previous := syscall.Umask(umask)
			code := run(nil, recordInto(dir), strings.NewReader(preToolUse), io.Discard, clock.NewManual(testTime))
			syscall.Umask(previous)

			if code != 0 {
				t.Errorf("exit code = %d, want 0", code)
			}
			for _, name := range []string{preToolUseStem + ".json", preToolUseStem + ".meta.json"} {
				info, err := os.Stat(filepath.Join(dir, name))
				if err != nil {
					t.Fatal(err)
				}
				if got := info.Mode(); got != 0o600 {
					t.Errorf("umask %04o: mode of %s = %v, want -rw-------", umask, name, got)
				}
			}
		}
	})
	t.Run("should_keep_every_payload_when_twenty_recorders_run_at_the_same_instant", func(t *testing.T) {
		dir := t.TempDir()
		stopped := clock.NewManual(testTime)
		var wg sync.WaitGroup
		for i := range 20 {
			wg.Go(func() {
				id := strconv.Itoa(i)
				run([]string{id}, recordInto(dir), strings.NewReader(`{"hook_event_name":"Stop","id":"`+id+`"}`), io.Discard, stopped)
			})
		}
		wg.Wait()

		if got := len(fileNames(t, dir)); got != 40 {
			t.Fatalf("%d files, want 40", got)
		}
		seen := map[string]bool{}
		for n := 1; n <= 20; n++ {
			stem := fmt.Sprintf("%s-Stop-%d", testStamp, n)
			var payload struct{ ID string }
			var meta struct{ Arguments []string }
			decode(t, readFile(t, dir, stem+".json"), &payload)
			decode(t, readFile(t, dir, stem+".meta.json"), &meta)
			if !slices.Equal(meta.Arguments, []string{payload.ID}) {
				t.Errorf("%s: payload of recorder %s has the sidecar of recorder %v", stem, payload.ID, meta.Arguments)
			}
			seen[payload.ID] = true
		}
		if len(seen) != 20 {
			t.Errorf("%d different payloads, want 20", len(seen))
		}
	})
}

func TestEnvironmentInSidecar(t *testing.T) {
	t.Run("should_list_names_and_no_values_when_environment_has_claude_variables", func(t *testing.T) {
		dir := t.TempDir()
		environ := append(recordInto(dir),
			"CLAUDE_CODE_ENTRYPOINT=value-one", "CLAUDECODE=value-two", "CLAUDE_EMPTY=", "CLAUDE_AGAIN=value=three",
			"claude_lower=value-four", "NOT_CLAUDE=CLAUDE_VALUE", "TOKEN=value-five",
			// Its path must not leak through the note about the reply either.
			"SIGNALBOX_RECORD_REPLY="+filepath.Join(dir, "no-such-reply"))

		mustStaySilent(t, call{environ: environ, stdin: preToolUse})

		wantFields(t, readSidecar(t, dir), map[string]any{
			"claude_variables": []any{"CLAUDECODE", "CLAUDE_AGAIN", "CLAUDE_CODE_ENTRYPOINT", "CLAUDE_EMPTY"},
			"ai_agent":         map[string]any{"set": false, "value": ""},
		})
		wantNoValues(t, dir, environ)
	})
	t.Run("should_record_the_ai_agent_value_and_no_other_value_when_it_is_set", func(t *testing.T) {
		for _, value := range []string{"claude-code/1.2.3=x", ""} {
			dir := t.TempDir()
			environ := append(recordInto(dir), "AI_AGENT_OTHER=value-one", "CLAUDE_CODE=value-two", "MY_AI_AGENT=value-three")

			mustStaySilent(t, call{environ: append(environ, "AI_AGENT="+value), stdin: preToolUse})

			wantFields(t, readSidecar(t, dir), map[string]any{
				"claude_variables": []any{"CLAUDE_CODE"},
				"ai_agent":         map[string]any{"set": true, "value": value},
			})
			wantNoValues(t, dir, environ)
		}
	})
}

func TestRecordDir(t *testing.T) {
	t.Run("should_refuse_when_record_dir_is_inside_a_git_work_tree", func(t *testing.T) {
		root := t.TempDir()
		for _, dir := range []string{"clone/.git", "clone/deep/er", "linked/deep", "outside"} {
			if err := os.MkdirAll(filepath.Join(root, dir), 0o700); err != nil {
				t.Fatal(err)
			}
		}
		// A linked work tree and a submodule have a file with this name.
		writeFile(t, filepath.Join(root, "linked/.git"), "gitdir: elsewhere\n")
		link := filepath.Join(root, "outside/link")
		if err := os.Symlink(filepath.Join(root, "clone/deep"), link); err != nil {
			t.Fatal(err)
		}
		before := tree(t, root)
		for _, dir := range []string{
			"clone", "clone/deep/er", "clone/.git", "linked", "linked/deep", "outside/link", "outside/link/er",
		} {
			mustStaySilent(t, call{environ: recordInto(filepath.Join(root, dir)), stdin: preToolUse})
			if after := tree(t, root); !slices.Equal(after, before) {
				t.Fatalf("SIGNALBOX_RECORD_DIR=%s: tree = %q, want %q", dir, after, before)
			}
		}

		// The same tree takes a recording next to the work trees.
		mustStaySilent(t, call{environ: recordInto(filepath.Join(root, "outside")), stdin: preToolUse})
		wantNames(t, filepath.Join(root, "outside"), preToolUseStem+".json", preToolUseStem+".meta.json", "link")
	})
	t.Run("should_refuse_when_a_relative_record_dir_is_inside_a_git_work_tree", func(t *testing.T) {
		root := t.TempDir()
		if err := os.MkdirAll(filepath.Join(root, "clone/.git"), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(root, "clone/deep/records"), 0o700); err != nil {
			t.Fatal(err)
		}
		t.Chdir(filepath.Join(root, "clone/deep"))

		mustStaySilent(t, call{environ: recordInto("records"), stdin: preToolUse})

		wantNames(t, filepath.Join(root, "clone/deep/records"))
	})
	t.Run("should_write_nothing_to_the_working_directory_when_record_dir_is_unset_or_empty", func(t *testing.T) {
		dir := t.TempDir()
		t.Chdir(dir)

		mustStaySilent(t, call{stdin: preToolUse})
		mustStaySilent(t, call{environ: recordInto(""), stdin: preToolUse})

		wantNames(t, dir)
	})
	t.Run("should_write_nothing_and_exit_zero_when_record_dir_is_missing_a_file_or_not_writable", func(t *testing.T) {
		root := t.TempDir()
		writeFile(t, filepath.Join(root, "file"), "text")
		if err := os.Mkdir(filepath.Join(root, "read-only"), 0o500); err != nil {
			t.Fatal(err)
		}
		reply := filepath.Join(root, "reply.json")
		writeFile(t, reply, matchingReply)
		names := []string{"missing", "missing/deeper", "file", "read-only"}
		if os.Geteuid() == 0 {
			names = names[:3] // root may write to any directory
		}
		before := tree(t, root)
		for _, name := range names {
			environ := append(recordInto(filepath.Join(root, name)), "SIGNALBOX_RECORD_REPLY="+reply)
			mustStaySilent(t, call{environ: environ, stdin: preToolUse})
			if after := tree(t, root); !slices.Equal(after, before) {
				t.Errorf("SIGNALBOX_RECORD_DIR=%s: tree = %q, want %q", name, after, before)
			}
		}
	})
}

func TestReply(t *testing.T) {
	t.Run("should_stay_silent_and_exit_zero_when_reply_file_is_missing_malformed_or_names_another_event", func(t *testing.T) {
		const (
			unreadable = "ignored: the reply file cannot be read"
			malformed  = "ignored: the reply file is malformed"
			otherEvent = "ignored: the payload does not name the event of the reply"
		)
		for _, tt := range []struct {
			name, reply, payload, wantNote string
		}{
			{"empty", "", preToolUse, malformed},
			{"not json", "prepared", preToolUse, malformed},
			{"null", "null", preToolUse, malformed},
			{"trailing text", matchingReply + "x", preToolUse, malformed},
			{"no event", `{"stdout":"prepared","exit_code":2}`, preToolUse, malformed},
			{"no stdout", `{"event":"PreToolUse","exit_code":2}`, preToolUse, malformed},
			{"no exit code", `{"event":"PreToolUse","stdout":"prepared"}`, preToolUse, malformed},
			{"exit code below 0", `{"event":"PreToolUse","stdout":"prepared","exit_code":-1}`, preToolUse, malformed},
			{"exit code above 255", `{"event":"PreToolUse","stdout":"prepared","exit_code":256}`, preToolUse, malformed},
			{"exit code is text", `{"event":"PreToolUse","stdout":"prepared","exit_code":"2"}`, preToolUse, malformed},
			{"another event", matchingReply, `{"hook_event_name":"Stop"}`, otherEvent},
			{"another case", matchingReply, `{"hook_event_name":"pretooluse"}`, otherEvent},
			{"event only in the argument", matchingReply, "{}", otherEvent},
			{"event unknown", `{"event":"unknown","stdout":"prepared","exit_code":2}`, "", otherEvent},
			{"missing", "missing", preToolUse, unreadable},
		} {
			t.Run(tt.name, func(t *testing.T) {
				dir := t.TempDir()
				reply := filepath.Join(t.TempDir(), "reply.json")
				if tt.name != "missing" {
					writeFile(t, reply, tt.reply)
				}
				c := call{environ: append(recordInto(dir), "SIGNALBOX_RECORD_REPLY="+reply), stdin: tt.payload}
				if tt.name == "event only in the argument" {
					c.args = []string{"PreToolUse"}
				}

				mustStaySilent(t, c)

				meta := readSidecar(t, dir)
				if got := meta["reply"]; got != tt.wantNote || meta["exit_code"] != 0.0 {
					t.Errorf("reply = %v, exit_code = %v, want %q and 0", got, meta["exit_code"], tt.wantNote)
				}
			})
		}
	})
	t.Run("should_ignore_the_reply_and_say_why_when_the_payload_was_cut", func(t *testing.T) {
		dir := t.TempDir()
		reply := filepath.Join(t.TempDir(), "reply.json")
		writeFile(t, reply, matchingReply)
		payload := `{"hook_event_name":"PreToolUse","x":"` + strings.Repeat("x", maxPayload) + `"}`
		stdin := strings.NewReader(payload)
		var stdout strings.Builder

		// Not mustStaySilent, which would print the payload when it fails.
		code := run([]string{"Stop"}, append(recordInto(dir), "SIGNALBOX_RECORD_REPLY="+reply), stdin, &stdout, clock.NewManual(testTime))

		if code != 0 || stdout.String() != "" {
			t.Errorf("exit code = %d, stdout = %q, want 0 and none", code, stdout.String())
		}
		wantFields(t, readSidecar(t, dir), map[string]any{
			"event": "Stop", "event_source": "argument", "truncated": true, "exit_code": 0.0,
			"reply": "ignored: the payload was cut",
		})
	})
	t.Run("should_ignore_the_reply_file_when_it_is_larger_than_1_MiB", func(t *testing.T) {
		for _, tt := range []struct {
			size, wantCode int
			wantNote       string
		}{
			{1 << 20, 2, "used"},
			{1<<20 + 1, 0, "ignored: the reply file cannot be read"},
		} {
			dir := t.TempDir()
			reply := filepath.Join(t.TempDir(), "reply.json")
			writeFile(t, reply, padded(matchingReply, tt.size))

			code, _ := call{environ: append(recordInto(dir), "SIGNALBOX_RECORD_REPLY="+reply), stdin: preToolUse}.run()

			if code != tt.wantCode {
				t.Errorf("reply file of %d bytes: exit code = %d, want %d", tt.size, code, tt.wantCode)
			}
			wantFields(t, readSidecar(t, dir), map[string]any{"reply": tt.wantNote})
		}
	})
	t.Run("should_accept_the_exit_code_when_it_is_0_or_255", func(t *testing.T) {
		for _, want := range []int{0, 255} {
			dir := t.TempDir()
			reply := filepath.Join(t.TempDir(), "reply.json")
			writeFile(t, reply, fmt.Sprintf(`{"event":"PreToolUse","stdout":"","exit_code":%d}`, want))

			code, stdout := call{environ: append(recordInto(dir), "SIGNALBOX_RECORD_REPLY="+reply), stdin: preToolUse}.run()

			if code != want || stdout != "" {
				t.Errorf("exit code = %d, stdout = %q, want %d and none", code, stdout, want)
			}
			wantFields(t, readSidecar(t, dir), map[string]any{"reply": "used", "exit_code": float64(want)})
		}
	})
}

// writerFunc is a stdout that a test can make fail.
type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(p []byte) (int, error) { return f(p) }

func TestInternalError(t *testing.T) {
	reply := filepath.Join(t.TempDir(), "reply.json")
	writeFile(t, reply, matchingReply)

	t.Run("should_exit_zero_when_the_reply_cannot_be_written", func(t *testing.T) {
		failing := writerFunc(func([]byte) (int, error) { return 0, errors.New("closed") })
		environ := append(recordInto(t.TempDir()), "SIGNALBOX_RECORD_REPLY="+reply)
		if code := run(nil, environ, strings.NewReader(preToolUse), failing, clock.NewManual(testTime)); code != 0 {
			t.Errorf("exit code = %d, want 0", code)
		}
	})
	t.Run("should_exit_zero_when_it_panics", func(t *testing.T) {
		panicking := writerFunc(func([]byte) (int, error) { panic("kaboom") })
		environ := append(recordInto(t.TempDir()), "SIGNALBOX_RECORD_REPLY="+reply)
		if code := run(nil, environ, strings.NewReader(preToolUse), panicking, clock.NewManual(testTime)); code != 0 {
			t.Errorf("exit code = %d, want 0", code)
		}
	})
	t.Run("should_record_nothing_and_exit_zero_when_stdin_cannot_be_read_to_the_end", func(t *testing.T) {
		// The second payload breaks off after the part that is recorded.
		for _, payload := range []string{preToolUse, padded(preToolUse, maxPayload)} {
			dir := t.TempDir()
			stdin := io.MultiReader(strings.NewReader(payload), iotest.ErrReader(errors.New("broken")))
			environ := append(recordInto(dir), "SIGNALBOX_RECORD_REPLY="+reply)
			var stdout strings.Builder

			code := run(nil, environ, stdin, &stdout, clock.NewManual(testTime))

			if code != 0 || stdout.String() != "" {
				t.Errorf("%d bytes: exit code = %d, stdout = %q, want 0 and none", len(payload), code, stdout.String())
			}
			wantNames(t, dir)
		}
	})
	t.Run("should_give_no_reply_when_the_sidecar_cannot_be_written", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, preToolUseStem+".meta.json"), "taken")

		mustStaySilent(t, call{environ: append(recordInto(dir), "SIGNALBOX_RECORD_REPLY="+reply), stdin: preToolUse})

		wantNames(t, dir, preToolUseStem+".json", preToolUseStem+".meta.json")
		if got := readFile(t, dir, preToolUseStem+".meta.json"); got != "taken" {
			t.Errorf("the file in the place of the sidecar = %q, want it unchanged", got)
		}
	})
}

// call is one run of the recorder inside the test process.
type call struct {
	args, environ []string
	stdin         string
}

func (c call) run() (code int, stdout string) {
	var out strings.Builder
	code = run(c.args, c.environ, strings.NewReader(c.stdin), &out, clock.NewManual(testTime))
	return code, out.String()
}

// mustStaySilent runs c and fails the test unless it exits 0 and prints
// nothing.
func mustStaySilent(t *testing.T, c call) {
	t.Helper()
	if code, stdout := c.run(); code != 0 || stdout != "" {
		t.Errorf("%q: exit code = %d, stdout = %q, want 0 and none", c, code, stdout)
	}
}

func recordInto(dir string) []string { return []string{"SIGNALBOX_RECORD_DIR=" + dir} }

func writeFile(t *testing.T, name, text string) {
	t.Helper()
	if err := os.WriteFile(name, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, dir, name string) string {
	t.Helper()
	text, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

func decode(t *testing.T, text string, into any) {
	t.Helper()
	if err := json.Unmarshal([]byte(text), into); err != nil {
		t.Fatalf("%v in %q", err, text)
	}
}

func fileNames(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.Name()
	}
	return names
}

func wantNames(t *testing.T, dir string, want ...string) {
	t.Helper()
	if got := fileNames(t, dir); !slices.Equal(got, want) {
		t.Fatalf("files = %q, want %q", got, want)
	}
}

// padded returns text with spaces after it, size bytes in all.
func padded(text string, size int) string {
	return text + strings.Repeat(" ", size-len(text))
}

// tree lists everything below root.
func tree(t *testing.T, root string) []string {
	t.Helper()
	var names []string
	err := filepath.WalkDir(root, func(name string, _ fs.DirEntry, err error) error {
		names = append(names, name)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return names
}

// readSidecar returns the fields of the only sidecar in dir.
func readSidecar(t *testing.T, dir string) map[string]any {
	t.Helper()
	names := slices.DeleteFunc(fileNames(t, dir), func(name string) bool { return !strings.HasSuffix(name, ".meta.json") })
	if len(names) != 1 {
		t.Fatalf("sidecars = %q, want one", names)
	}
	var fields map[string]any
	decode(t, readFile(t, dir, names[0]), &fields)
	return fields
}

func wantFields(t *testing.T, got, want map[string]any) {
	t.Helper()
	for name, value := range want {
		if fmt.Sprintf("%#v", got[name]) != fmt.Sprintf("%#v", value) {
			t.Errorf("sidecar field %s = %#v, want %#v", name, got[name], value)
		}
	}
}

// wantNoValues fails the test when the value of a variable in environ is part
// of a file name in dir or of a sidecar.
func wantNoValues(t *testing.T, dir string, environ []string) {
	t.Helper()
	for _, name := range fileNames(t, dir) {
		text := name
		if strings.HasSuffix(name, ".meta.json") {
			text += readFile(t, dir, name)
		}
		for _, variable := range environ {
			if _, value, _ := strings.Cut(variable, "="); value != "" && strings.Contains(text, value) {
				t.Errorf("%s shows the value of %s", name, variable)
			}
		}
	}
}
