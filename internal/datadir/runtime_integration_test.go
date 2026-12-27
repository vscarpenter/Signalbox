//go:build integration

package datadir_test

import (
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/vscarpenter/Signalbox/internal/buildinfo"
	"github.com/vscarpenter/Signalbox/internal/datadir"
	"github.com/vscarpenter/Signalbox/internal/testutil/homeguard"
)

// address is one that no test listens on or connects to.
const address = "127.0.0.1:49152"

func writeRuntime(t *testing.T, dir *datadir.Dir, address string) {
	t.Helper()
	if err := dir.WriteRuntime(address); err != nil {
		t.Fatalf("WriteRuntime: %v", err)
	}
}

func TestWriteRuntime(t *testing.T) {
	t.Run("should_write_runtime_file_with_mode_0600_when_umask_is_permissive", func(t *testing.T) {
		path := filepath.Join(homeguard.New(t), "signalbox")
		setUmask(t, 0)
		writeRuntime(t, openDir(t, path), address)

		file := filepath.Join(path, "runtime.json")
		wantMode(t, file, 0o600)
		wantNames(t, path, "runtime.json", "signalbox.lock")
		want := fmt.Sprintf(`{"pid":%d,"address":"127.0.0.1:49152","startedAt":"2026-12-26T16:29:03.250Z","version":%q}`+"\n",
			os.Getpid(), buildinfo.Version)
		if got, err := os.ReadFile(file); err != nil || string(got) != want {
			t.Errorf("runtime.json = %s, %v; want %s", got, err, want)
		}
	})

	t.Run("should_put_a_new_file_in_place_when_the_runtime_file_is_written_again", func(t *testing.T) {
		path := filepath.Join(homeguard.New(t), "signalbox")
		dir := openDir(t, path)
		writeRuntime(t, dir, "127.0.0.1:1")
		old, err := os.Open(filepath.Join(path, "runtime.json"))
		if err != nil {
			t.Fatal(err)
		}
		defer old.Close()
		writeRuntime(t, dir, address)

		// A reader that has the old file open still reads all of it.
		before, beforeErr := old.Stat()
		after, afterErr := os.Stat(old.Name())
		if beforeErr != nil || afterErr != nil || os.SameFile(before, after) {
			t.Errorf("the file was written in place (%v, %v), want a new one", beforeErr, afterErr)
		}
		wantAddress(t, path, address)
	})
}

func TestRuntimeAddress(t *testing.T) {
	t.Run("should_give_back_the_address_when_it_is_ipv6_with_the_highest_port", func(t *testing.T) {
		path := filepath.Join(homeguard.New(t), "signalbox")
		writeRuntime(t, openDir(t, path), "[::1]:65535")
		wantAddress(t, path, "[::1]:65535")
	})
}

func TestTemporaryFile(t *testing.T) {
	t.Run("should_not_write_through_a_link_when_one_has_the_name_of_the_temporary_file", func(t *testing.T) {
		root := homeguard.New(t)
		path, target := filepath.Join(root, "signalbox"), filepath.Join(root, "target")
		write(t, target, "content")
		dir := openDir(t, path)
		if err := os.Symlink(target, filepath.Join(path, "runtime.json.tmp")); err != nil {
			t.Fatal(err)
		}
		before := snapshot(t, target)
		if err := dir.WriteRuntime(address); err == nil {
			t.Error("WriteRuntime gives no error, want one")
		}
		if after := snapshot(t, target); after != before {
			t.Errorf("WriteRuntime wrote through the link.\nbefore: %safter: %s", before, after)
		}
		wantNames(t, path, "signalbox.lock")
	})
}

// limitEnv, when set, tells TestWriteInPart that it is the child half. Its value
// is the data directory that the child opens.
const limitEnv = "SIGNALBOX_TEST_DATADIR_LIMIT"

// TestWriteInPart runs its own test binary a second time, because the limit in
// writeInPart holds for every file of a process. This process can write files of
// its own: without -count, go test has it log which files the tests open.
func TestWriteInPart(t *testing.T) {
	if path := os.Getenv(limitEnv); path != "" {
		writeInPart(t, path)
		return
	}

	t.Run("should_keep_the_former_file_when_the_new_one_is_written_only_in_part", func(t *testing.T) {
		path := filepath.Join(homeguard.New(t), "signalbox")
		child := childCommand(t, "TestWriteInPart", limitEnv+"="+path)
		if output, err := child.CombinedOutput(); err != nil {
			t.Errorf("the child: %v\n%s", err, output)
		}
		wantNames(t, path, "runtime.json", "signalbox.lock")
		wantAddress(t, path, address)
	})
}

// writeInPart writes the runtime file twice. As on a full disk, the first bytes
// of the second one are written and the rest is not.
func writeInPart(t *testing.T, path string) {
	dir := openDir(t, path)
	writeRuntime(t, dir, address)

	var before syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_FSIZE, &before); err != nil {
		t.Fatal(err)
	}
	signal.Ignore(syscall.SIGXFSZ) // it would end the process
	if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &syscall.Rlimit{Cur: 10, Max: before.Max}); err != nil {
		t.Fatal(err)
	}
	if err := dir.WriteRuntime("127.0.0.1:1"); err == nil {
		t.Error("WriteRuntime gives no error, want one")
	}
	// With -cover the child writes a file when it ends.
	if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &before); err != nil {
		t.Error(err)
	}
}

func TestWriteRuntimeFails(t *testing.T) {
	t.Run("should_leave_no_temporary_file_when_the_runtime_file_cannot_be_replaced", func(t *testing.T) {
		path := filepath.Join(homeguard.New(t), "signalbox")
		dir := openDir(t, path)
		makeDir(t, filepath.Join(path, "runtime.json"), 0o700)
		if err := dir.WriteRuntime(address); err == nil {
			t.Error("WriteRuntime gives no error, want one")
		}
		wantNames(t, path, "runtime.json", "signalbox.lock")
	})

	t.Run("should_write_nothing_when_the_address_is_not_host_and_port", func(t *testing.T) {
		path := filepath.Join(homeguard.New(t), "signalbox")
		dir := openDir(t, path)
		for _, bad := range []string{
			"127.0.0.1", ":1001", "127.0.0.1:", "127.0.0.1:0", "127.0.0.1:65536", "127.0.0.1:http",
			"http://127.0.0.1:1001", "::1:1001", " ", "",
		} {
			if err := dir.WriteRuntime(bad); !errors.Is(err, datadir.ErrBadAddress) {
				t.Errorf("WriteRuntime(%q): error = %v, want ErrBadAddress", bad, err)
			}
		}
		wantNames(t, path, "signalbox.lock")
	})
}

func TestRemoveRuntime(t *testing.T) {
	t.Run("should_remove_runtime_file_when_shutdown_completes", func(t *testing.T) {
		path := filepath.Join(homeguard.New(t), "signalbox")
		dir := openDir(t, path)
		writeRuntime(t, dir, address)
		wantNames(t, path, "runtime.json", "signalbox.lock")
		for range 2 { // the second finds no file
			if err := dir.RemoveRuntime(); err != nil {
				t.Errorf("RemoveRuntime: %v", err)
			}
		}
		if err := dir.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
		wantNames(t, path, "signalbox.lock")
	})

	t.Run("should_leave_runtime_file_alone_when_handle_is_closed", func(t *testing.T) {
		path := filepath.Join(homeguard.New(t), "signalbox")
		old := openDir(t, path)
		if err := old.Close(); err != nil {
			t.Fatal(err)
		}
		writeRuntime(t, openDir(t, path), address)
		before := snapshot(t, path)
		if err := old.WriteRuntime("127.0.0.1:1"); err == nil {
			t.Error("WriteRuntime after Close gives no error")
		}
		if err := old.RemoveRuntime(); err == nil {
			t.Error("RemoveRuntime after Close gives no error")
		}
		if after := snapshot(t, path); after != before {
			t.Errorf("the closed handle changed the directory.\nbefore:\n%safter:\n%s", before, after)
		}
	})
}

func TestStaleRuntimeFile(t *testing.T) {
	t.Run("should_replace_stale_runtime_file_when_lock_is_free_after_a_crash", func(t *testing.T) {
		path := filepath.Join(homeguard.New(t), "signalbox")
		makeDir(t, path, 0o700)
		// The process with this pid is alive: it is this test.
		write(t, filepath.Join(path, "runtime.json"), fmt.Sprintf(
			`{"pid":%d,"address":"127.0.0.1:1","startedAt":"2026-12-25T00:00:00.000Z","version":"old"}`, os.Getpid()))
		write(t, filepath.Join(path, "runtime.json.tmp"), `{"pid"`)

		dir := openDir(t, path)
		wantNames(t, path, "keep", "signalbox.lock")
		writeRuntime(t, dir, address)
		wantAddress(t, path, address)
	})
}

func TestReadRuntime(t *testing.T) {
	t.Run("should_ignore_members_when_the_reader_does_not_know_them", func(t *testing.T) {
		path := homeguard.New(t)
		write(t, filepath.Join(path, "runtime.json"),
			`{"pid":7,"address":"127.0.0.1:49152","startedAt":"2026-12-26T16:29:03.250Z","version":"9","socket":{"a":1}}`)
		want := datadir.Runtime{PID: 7, Address: address, StartedAt: "2026-12-26T16:29:03.250Z", Version: "9"}
		if got, err := datadir.ReadRuntime(path); err != nil || got != want {
			t.Errorf("ReadRuntime = %+v, %v; want %+v", got, err, want)
		}
	})
}

// malformed are runtime files that count as none.
var malformed = map[string]string{
	"empty file":              ``,
	"half an object":          `{"pid":1,"address":"127.0.0.1:49152"`,
	"address without a port":  `{"pid":1,"address":"127.0.0.1","startedAt":"2026-12-26T16:29:03.250Z","version":"1"}`,
	"no address":              `{"pid":1,"startedAt":"2026-12-26T16:29:03.250Z","version":"1"}`,
	"no object":               `null`,
	"text after the object":   `{"pid":1,"address":"127.0.0.1:49152","startedAt":"2026-12-26T16:29:03.250Z","version":"1"} x`,
	"pid that is text":        `{"pid":"1","address":"127.0.0.1:49152","startedAt":"2026-12-26T16:29:03.250Z","version":"1"}`,
	"time in another form":    `{"pid":1,"address":"127.0.0.1:49152","startedAt":"yesterday","version":"1"}`,
	"time without a fraction": `{"pid":1,"address":"127.0.0.1:49152","startedAt":"2026-12-26T16:29:03Z","version":"1"}`,
}

func TestMalformedRuntimeFile(t *testing.T) {
	t.Run("should_report_no_runtime_file_when_it_is_malformed", func(t *testing.T) {
		for name, content := range malformed {
			t.Run(name, func(t *testing.T) {
				path := homeguard.New(t)
				write(t, filepath.Join(path, "runtime.json"), content)
				wantNoRuntimeFile(t, path)
			})
		}
		t.Run("missing", func(t *testing.T) { wantNoRuntimeFile(t, homeguard.New(t)) })
		t.Run("not a file", func(t *testing.T) {
			path := homeguard.New(t)
			makeDir(t, filepath.Join(path, "runtime.json"), 0o700)
			wantNoRuntimeFile(t, path)
		})
	})
}

func TestLargeRuntimeFile(t *testing.T) {
	t.Run("should_read_only_the_first_16_kib_when_the_file_is_larger", func(t *testing.T) {
		const start = `{"pid":1,"address":"127.0.0.1:49152","startedAt":"2026-12-26T16:29:03.250Z","version":"`
		const limit = 16 << 10
		path := homeguard.New(t)
		content := start + strings.Repeat("1", limit-len(start)-len(`"}`)) + `"}`
		write(t, filepath.Join(path, "runtime.json"), content)
		wantAddress(t, path, address)

		write(t, filepath.Join(path, "runtime.json"), start+"1"+strings.TrimPrefix(content, start))
		wantNoRuntimeFile(t, path)
	})
}

func TestRuntimeFileThatIsAPipe(t *testing.T) {
	t.Run("should_report_no_runtime_file_at_once_when_it_is_a_named_pipe", func(t *testing.T) {
		for _, hasWriter := range []bool{false, true} {
			path := homeguard.New(t)
			name := filepath.Join(path, "runtime.json")
			if err := syscall.Mkfifo(name, 0o600); err != nil {
				t.Fatal(err)
			}
			if hasWriter { // one that says nothing
				writer, err := os.OpenFile(name, os.O_RDWR, 0)
				if err != nil {
					t.Fatal(err)
				}
				defer writer.Close()
			}
			result := make(chan error, 1)
			go func() {
				_, err := datadir.ReadRuntime(path)
				result <- err
			}()
			select {
			case err := <-result:
				if !errors.Is(err, datadir.ErrNoRuntimeFile) {
					t.Errorf("writer %v: error = %v, want ErrNoRuntimeFile", hasWriter, err)
				}
			case <-time.After(5 * time.Second):
				t.Errorf("writer %v: ReadRuntime still waits after 5 seconds", hasWriter)
			}
		}
	})
}

func wantAddress(t *testing.T, dir, want string) {
	t.Helper()
	if got, err := datadir.ReadRuntime(dir); err != nil || got.Address != want {
		t.Errorf("ReadRuntime = %+v, %v; want the address %s", got, err, want)
	}
}

func wantNoRuntimeFile(t *testing.T, dir string) {
	t.Helper()
	got, err := datadir.ReadRuntime(dir)
	if !errors.Is(err, datadir.ErrNoRuntimeFile) || got != (datadir.Runtime{}) {
		t.Errorf("ReadRuntime = %+v, %v; want ErrNoRuntimeFile", got, err)
	}
}
