//go:build integration

package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/vscarpenter/Signalbox/internal/private"
)

// openWith opens the store in dir in the environment env, and closes it again if
// that works. It returns the error of the open.
func openWith(t *testing.T, env environment, dir string) error {
	t.Helper()
	s, err := env.open(t.Context(), dir)
	if err == nil {
		closeStore(t, s)
	}
	return err
}

func wantRefusal(t *testing.T, err error, want string) {
	t.Helper()
	var refused *private.RefusedError
	if !errors.As(err, &refused) || err.Error() != want {
		t.Errorf("error = %v, want a RefusedError: %s", err, want)
	}
}

// withoutWAL names a part of SQLite that has no shared memory, like a network
// file system.
const withoutWAL = "&vfs=unix-none"

func TestWALCheck(t *testing.T) {
	noWAL := environmentWith(func(env *environment) {
		env.tryWAL = func(ctx context.Context, dsn string) error { return tryWAL(ctx, dsn+withoutWAL) }
	})
	wantWALError := func(t *testing.T, err error, dir string) {
		t.Helper()
		want := "the file system of " + dir + " does not support SQLite WAL mode (journal_mode is delete, but it must be wal);" +
			" move the directory to a local disk, or choose a new one there, with --data-dir or SIGNALBOX_HOME"
		var unsupported *WALError
		if !errors.As(err, &unsupported) || unsupported.Dir != dir || err.Error() != want {
			t.Errorf("error = %v, want a WALError: %s", err, want)
		}
	}

	t.Run("should_refuse_with_directory_named_when_write_and_checkpoint_check_fails", func(t *testing.T) {
		dir := newDir(t)
		wantWALError(t, openWith(t, noWAL, dir), dir)
		wantNames(t, dir, "signalbox.lock")
	})

	t.Run("should_leave_the_database_files_alone_when_the_wal_test_fails", func(t *testing.T) {
		dir := newDir(t)
		leaveLog(t, dir)
		before := snapshot(t, dir)
		wantWALError(t, openWith(t, noWAL, dir), dir)
		wantUnchanged(t, before, snapshot(t, dir))
	})

	t.Run("should_fail_the_wal_test_when_the_database_has_no_log", func(t *testing.T) {
		path := filepath.Join(newDir(t), "test.db")
		writeFile(t, path, "")
		if err := tryWAL(t.Context(), writerDSN(path)); err != nil {
			t.Errorf("with a log: error = %v, want none", err)
		}
		if err := os.Truncate(path, 0); err != nil {
			t.Fatal(err)
		}
		const want = "journal_mode is delete, but it must be wal"
		if err := tryWAL(t.Context(), writerDSN(path)+withoutWAL); err == nil || err.Error() != want {
			t.Errorf("without a log: error = %v, want %s", err, want)
		}
	})

	t.Run("should_fail_the_wal_test_when_a_checkpoint_cannot_copy_every_page", func(t *testing.T) {
		// A read that began before the write keeps the older pages in place.
		path := filepath.Join(newDir(t), "test.db")
		writeFile(t, path, "")
		reader := rawDB(t, path, "journal_mode(WAL)")
		for _, statement := range []string{createRows, "BEGIN", "SELECT count(*) FROM rows"} {
			if _, err := reader.Exec(statement); err != nil {
				t.Fatal(err)
			}
		}
		if err := tryWAL(t.Context(), writerDSN(path)); err == nil || !strings.Contains(err.Error(), "a checkpoint answers") {
			t.Errorf("error = %v, want one about the checkpoint", err)
		}
	})

	t.Run("should_remove_the_wal_test_file_when_a_crash_left_it", func(t *testing.T) {
		dir := newDir(t)
		target := filepath.Join(filepath.Dir(dir), "target")
		writeFile(t, target, "content")
		before := describe(t, target)
		if err := os.Symlink(target, filepath.Join(dir, "wal-check.db")); err != nil {
			t.Fatal(err)
		}
		for _, suffix := range []string{"-wal", "-shm", "-journal"} {
			writeFile(t, filepath.Join(dir, "wal-check.db"+suffix), "left by a crash")
		}
		// SQLite would remove some of them itself, so this looks before it runs.
		env := environmentWith(func(env *environment) {
			env.tryWAL = func(ctx context.Context, dsn string) error {
				wantNames(t, dir, "signalbox.lock", "wal-check.db")
				return tryWAL(ctx, dsn)
			}
		})
		if err := openWith(t, env, dir); err != nil {
			t.Error(err)
		}
		wantNames(t, dir, "signalbox.db", "signalbox.lock")
		wantUnchanged(t, before, describe(t, target))
	})

	t.Run("should_fail_and_name_the_path_when_the_wal_test_file_cannot_be_removed", func(t *testing.T) {
		for _, name := range []string{"wal-check.db", "wal-check.db-wal"} {
			dir := newDir(t)
			inTheWay := filepath.Join(dir, name)
			if err := os.Mkdir(inTheWay, 0o700); err != nil {
				t.Fatal(err)
			}
			err := openWith(t, systemEnvironment(), dir)
			var pathError *fs.PathError
			if !errors.As(err, &pathError) || pathError.Path != inTheWay || pathError.Op != "remove" {
				t.Errorf("error = %v, want that %s cannot be removed", err, inTheWay)
			}
			wantNames(t, dir, "signalbox.lock", name)
		}
	})
}

// A codeError stands for an error of SQLite with an extended result code.
type codeError int

func (e codeError) Error() string { return fmt.Sprintf("an error of SQLite (%d)", int(e)) }

func (e codeError) Code() int { return int(e) }

func TestWALCheckFails(t *testing.T) {
	// wantCannotWrite checks an error that does not send a person to another
	// directory. An empty store there would have no holds.
	wantCannotWrite := func(t *testing.T, err error, dir string) {
		t.Helper()
		var unsupported *WALError
		if err == nil || !strings.HasPrefix(err.Error(), "cannot write to "+dir+": ") || errors.As(err, &unsupported) ||
			strings.Contains(err.Error(), "SIGNALBOX_HOME") {
			t.Errorf("error = %v, want that %s cannot be written, and nothing about WAL or another directory", err, dir)
		}
	}

	t.Run("should_blame_the_file_system_only_when_the_error_is_about_wal", func(t *testing.T) {
		const ( // https://www.sqlite.org/rescode.html
			generic, locked, full, cannotOpen       = 1, 5, 13, 14
			cannotGrowSharedMemory, cannotMapShared = 4874, 5386
		)
		dir := newDir(t)
		leaveLog(t, dir)
		before := snapshot(t, dir)
		for _, tt := range []struct {
			err   error
			noWAL bool
		}{
			{codeError(cannotMapShared), true},
			{checkpointError(1, 2, 2), true},
			{codeError(generic), false},
			{codeError(locked), false},
			{codeError(full), false},
			{codeError(cannotOpen), false},
			{codeError(cannotGrowSharedMemory), false},
			{errors.New("another error"), false},
		} {
			err := openWith(t, environmentWith(func(env *environment) {
				env.tryWAL = func(context.Context, string) error { return tt.err }
			}), dir)
			if !errors.Is(err, tt.err) {
				t.Errorf("error = %v, want one with %v", err, tt.err)
			}
			var unsupported *WALError
			if !tt.noWAL {
				wantCannotWrite(t, err, dir)
			} else if !errors.As(err, &unsupported) {
				t.Errorf("error = %v, want a WALError", err)
			}
		}
		wantUnchanged(t, before, snapshot(t, dir))
	})

	t.Run("should_name_no_other_directory_when_nothing_can_be_written", func(t *testing.T) {
		// A limit on the size of files stands for a full disk, which only root can
		// make. SQLite answers here with an error while it writes.
		for _, limit := range []uint64{0, pageSize, 5 * pageSize} {
			t.Run(fmt.Sprintf("after_%d_bytes", limit), func(t *testing.T) {
				dir, empty := newDir(t), newDir(t)
				leaveLog(t, dir)
				before := snapshot(t, dir)
				limitFileSize(t, limit)
				wantCannotWrite(t, openWith(t, systemEnvironment(), dir), dir)
				wantUnchanged(t, before, snapshot(t, dir))
				wantCannotWrite(t, openWith(t, systemEnvironment(), empty), empty)
				wantNames(t, empty, "signalbox.lock")
			})
		}
	})
}

// limitFileSize makes each write fail that would make a file longer than limit,
// in the whole process and until the test ends.
func limitFileSize(t *testing.T, limit uint64) {
	t.Helper()
	var before syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_FSIZE, &before); err != nil {
		t.Fatal(err)
	}
	signal.Ignore(syscall.SIGXFSZ) // it would end the process
	t.Cleanup(func() {
		if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &before); err != nil {
			t.Error(err)
		}
		signal.Reset(syscall.SIGXFSZ)
	})
	if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &syscall.Rlimit{Cur: limit, Max: before.Max}); err != nil {
		t.Fatal(err)
	}
}

func TestLogWithoutDatabase(t *testing.T) {
	t.Run("should_refuse_and_keep_the_log_when_the_database_beside_it_is_missing_or_empty", func(t *testing.T) {
		for name, lose := range loseDatabase {
			t.Run(name, func(t *testing.T) {
				dir := newDir(t)
				leaveLog(t, dir)
				path := filepath.Join(dir, "signalbox.db")
				if err := lose(path); err != nil {
					t.Fatal(err)
				}
				before := snapshot(t, dir)
				err := openWith(t, systemEnvironment(), dir)
				if err == nil || !strings.HasPrefix(err.Error(), path+" ") || !strings.Contains(err.Error(), adviceForLog) {
					t.Errorf("error = %v, want one for %s that says: %s", err, path, adviceForLog)
				}
				wantUnchanged(t, before, snapshot(t, dir))
			})
		}
	})

	t.Run("should_open_a_new_database_when_an_empty_log_is_all_that_is_left", func(t *testing.T) {
		dir := newDir(t)
		writeFile(t, filepath.Join(dir, "signalbox.db-wal"), "")
		s := openStore(t, dir)
		write(t, s, createRows, insertRow("a"))
		wantText(t, s.reader, allRows, "a")
	})
}

// loseDatabase has two ways to lose the file of a database beside its log.
var loseDatabase = map[string]func(path string) error{
	"missing": os.Remove,
	"empty":   func(path string) error { return os.Truncate(path, 0) },
}

const adviceForLog = "(it is missing or empty, but signalbox.db-wal has content: put signalbox.db back, " +
	"or move that log away before a backup takes its place); signalbox has not changed it"

func TestPrivateFiles(t *testing.T) {
	t.Run("should_refuse_when_a_database_file_backups_or_shadow_has_a_loose_mode", func(t *testing.T) {
		dir := newDir(t)
		leaveLog(t, dir)
		writeFile(t, filepath.Join(dir, "signalbox.db-journal"), "")
		for _, name := range []string{"backups", "shadow"} {
			if err := os.Mkdir(filepath.Join(dir, name), 0o700); err != nil {
				t.Fatal(err)
			}
		}
		for _, tt := range []struct {
			name        string
			mode, right fs.FileMode
		}{
			{"signalbox.db", 0o640, 0o600}, {"signalbox.db-wal", 0o604, 0o600}, {"signalbox.db-shm", 0o644, 0o600},
			{"signalbox.db-journal", 0o660, 0o600},
			{"backups", 0o750, 0o700}, {"shadow", 0o701, 0o700},
		} {
			t.Run(tt.name, func(t *testing.T) {
				path := filepath.Join(dir, tt.name)
				if err := os.Chmod(path, tt.mode); err != nil {
					t.Fatal(err)
				}
				before := snapshot(t, dir)
				wantRefusal(t, openWith(t, systemEnvironment(), dir), fmt.Sprintf(
					"%s has mode %04o, but it must be %04o; run: chmod %o %s", path, tt.mode, tt.right, tt.right, path))
				wantUnchanged(t, before, snapshot(t, dir))
				if err := os.Chmod(path, tt.right); err != nil {
					t.Fatal(err)
				}
			})
		}
		wantText(t, openStore(t, dir).reader, "SELECT count(*) FROM rows", leftRows)
	})

	t.Run("should_refuse_when_a_database_file_backups_or_shadow_is_something_else", func(t *testing.T) {
		for _, tt := range []struct {
			name, reason string
			put          func(path string) error
		}{
			{"signalbox.db", "is a symbolic link", func(path string) error { return os.Symlink("elsewhere.db", path) }},
			{"signalbox.db", "is not a regular file", func(path string) error { return os.Mkdir(path, 0o700) }},
			{"signalbox.db-wal", "is a symbolic link", func(path string) error { return os.Symlink("signalbox.lock", path) }},
			{"signalbox.db-shm", "is not a regular file", func(path string) error { return os.Mkdir(path, 0o700) }},
			{"signalbox.db-journal", "is a symbolic link", func(path string) error { return os.Symlink("signalbox.lock", path) }},
			{"backups", "is not a directory", func(path string) error { return os.WriteFile(path, nil, 0o600) }},
			{"shadow", "is a symbolic link", func(path string) error { return os.Symlink(".", path) }},
		} {
			t.Run(tt.name, func(t *testing.T) {
				dir := newDir(t)
				path := filepath.Join(dir, tt.name)
				if err := tt.put(path); err != nil {
					t.Fatal(err)
				}
				before := snapshot(t, dir)
				wantRefusal(t, openWith(t, systemEnvironment(), dir), path+" "+tt.reason+"; signalbox does not use it")
				wantUnchanged(t, before, snapshot(t, dir))
			})
		}
	})

	t.Run("should_refuse_a_database_when_it_belongs_to_another_user", func(t *testing.T) {
		dir := newDir(t)
		path := filepath.Join(dir, "signalbox.db")
		writeFile(t, path, "")
		wantRefusal(t, checkPrivate(dir, os.Geteuid()+1), path+" belongs to another user; signalbox does not use it")
	})

	t.Run("should_refuse_and_leave_nothing_when_a_new_file_is_not_private", func(t *testing.T) {
		// For another user a new file fails the check by its owner.
		dir := newDir(t)
		env := environmentWith(func(env *environment) { env.uid++ })
		wantRefusal(t, openWith(t, env, dir), filepath.Join(dir, "wal-check.db")+
			" cannot be private, because the file system there does not keep permissions;"+
			" choose a place on another file system with --data-dir or SIGNALBOX_HOME")
		wantNames(t, dir, "signalbox.lock")
	})

	t.Run("should_refuse_when_a_side_file_is_loose_after_the_open", func(t *testing.T) {
		dir := newDir(t)
		log := filepath.Join(dir, "signalbox.db-wal")
		env := environmentWith(func(env *environment) {
			env.readPragma = func(ctx context.Context, db *sql.DB, name string) (string, error) {
				value, err := readPragma(ctx, db, name)
				_ = os.Chmod(log, 0o644) // the log is there when the reader has connected
				return value, err
			}
		})
		wantRefusal(t, openWith(t, env, dir), log+" has mode 0644, but it must be 0600; run: chmod 600 "+log)
		wantNames(t, dir, "signalbox.db", "signalbox.lock") // the handles are closed
	})
}

func TestPragmas(t *testing.T) {
	t.Run("should_refuse_when_a_pragma_reads_back_another_value", func(t *testing.T) {
		for _, tt := range []struct{ pragma, got, want string }{
			{"journal_mode", "delete", "wal"}, {"foreign_keys", "0", "1"}, {"recursive_triggers", "0", "1"},
		} {
			for handle, conns := range map[string]int{"writer": 1, "reader": 4} {
				t.Run(tt.pragma+"_of_the_"+handle, func(t *testing.T) {
					dir := newDir(t)
					leaveLog(t, dir)
					env := environmentWith(func(env *environment) {
						env.readPragma = func(ctx context.Context, db *sql.DB, name string) (string, error) {
							value, err := readPragma(ctx, db, name) // connects, as without the change
							if name == tt.pragma && db.Stats().MaxOpenConnections == conns {
								value = tt.got
							}
							return value, err
						}
					})
					err := openWith(t, env, dir)
					path := filepath.Join(dir, "signalbox.db")
					want := fmt.Sprintf("%s cannot be opened safely: pragma %s is %s, but it must be %s; no row was changed",
						path, tt.pragma, tt.got, tt.want)
					var refused *PragmaError
					if !errors.As(err, &refused) || err.Error() != want {
						t.Errorf("error = %v, want a PragmaError: %s", err, want)
					}
					wantNames(t, dir, "signalbox.db", "signalbox.lock") // the handles are closed
					wantText(t, openStore(t, dir).reader, "SELECT count(*) FROM rows", leftRows)
				})
			}
		}
	})

	t.Run("should_fail_when_a_pragma_cannot_be_read", func(t *testing.T) {
		dir := newDir(t)
		failure := errors.New("the pragma cannot be read")
		env := environmentWith(func(env *environment) {
			env.readPragma = func(context.Context, *sql.DB, string) (string, error) { return "", failure }
		})
		if err := openWith(t, env, dir); !errors.Is(err, failure) {
			t.Errorf("error = %v, want %v", err, failure)
		}
		wantNames(t, dir, "signalbox.db", "signalbox.lock")
	})
}
