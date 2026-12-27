//go:build integration

package datadir_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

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
		wantAddress(t, path, address, datadir.SourceRuntimeFile)
	})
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

	t.Run("should_write_nothing_when_the_address_has_no_bound_port", func(t *testing.T) {
		path := filepath.Join(homeguard.New(t), "signalbox")
		if err := openDir(t, path).WriteRuntime("127.0.0.1:0"); !errors.Is(err, datadir.ErrBadAddress) {
			t.Errorf("error = %v, want ErrBadAddress", err)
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
		wantAddress(t, path, address, datadir.SourceRuntimeFile)
	})
}

func TestReadRuntime(t *testing.T) {
	t.Run("should_resolve_address_from_runtime_file_when_no_flag_or_env_is_set", func(t *testing.T) {
		path := filepath.Join(homeguard.New(t), "signalbox")
		writeRuntime(t, openDir(t, path), address)
		wantAddress(t, path, address, datadir.SourceRuntimeFile)

		t.Setenv(datadir.AddressVariable, "127.0.0.1:49153")
		wantAddress(t, path, "127.0.0.1:49153", datadir.SourceEnvironment)
		if got, err := datadir.ReadRuntime(path); err != nil || got.Address != address {
			t.Errorf("ReadRuntime = %+v, %v; want the address of the file, whatever the variable says", got, err)
		}
		if got, source, err := datadir.ResolveAddress("127.0.0.1:1", path); got != "127.0.0.1:1" || source != datadir.SourceFlag {
			t.Errorf("address = %q from %q, %v; want the one of the flag", got, source, err)
		}
	})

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
	t.Run("should_fall_back_to_default_address_when_runtime_file_is_malformed", func(t *testing.T) {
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

func wantAddress(t *testing.T, dir, want string, wantSource datadir.AddressSource) {
	t.Helper()
	got, source, err := datadir.ResolveAddress("", dir)
	if err != nil || got != want || source != wantSource {
		t.Errorf("address = %q from %q, %v; want %q from %q", got, source, err, want, wantSource)
	}
}

func wantNoRuntimeFile(t *testing.T, dir string) {
	t.Helper()
	got, err := datadir.ReadRuntime(dir)
	if !errors.Is(err, datadir.ErrNoRuntimeFile) || got != (datadir.Runtime{}) {
		t.Errorf("ReadRuntime = %+v, %v; want ErrNoRuntimeFile", got, err)
	}
	wantAddress(t, dir, "127.0.0.1:4310", datadir.SourceDefault)
}
