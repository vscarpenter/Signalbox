//go:build integration

package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"modernc.org/sqlite"

	"github.com/vscarpenter/Signalbox/internal/testutil/homeguard"
)

func TestOpen(t *testing.T) {
	t.Run("should_report_wal_and_foreign_keys_on_when_store_opens", func(t *testing.T) {
		s := openStore(t, newDir(t))
		for _, handle := range []*sql.DB{s.writer, s.reader} {
			wantText(t, handle, "PRAGMA journal_mode", "wal")
			wantText(t, handle, "PRAGMA foreign_keys", "1")
		}
	})

	t.Run("should_create_database_files_with_mode_0600_when_umask_is_permissive", func(t *testing.T) {
		// 0277 takes a bit from the owner, so only a chmod gives 0600.
		for _, mask := range []int{0o000, 0o022, 0o277} {
			t.Run(fmt.Sprintf("umask_%04o", mask), func(t *testing.T) {
				dir := newDir(t)
				setUmask(t, mask)
				write(t, openStore(t, dir), createRows)
				for _, name := range []string{"signalbox.db", "signalbox.db-wal", "signalbox.db-shm"} {
					info, err := os.Lstat(filepath.Join(dir, name))
					if err != nil {
						t.Error(err)
					} else if info.Mode() != 0o600 {
						t.Errorf("mode of %s = %v, want -rw-------", name, info.Mode())
					}
				}
				wantNames(t, dir, "signalbox.db", "signalbox.db-shm", "signalbox.db-wal", "signalbox.lock")
			})
		}
	})

	t.Run("should_open_an_empty_database_file_like_a_new_one", func(t *testing.T) {
		// A start that is killed right after it made the file leaves it empty.
		dir := newDir(t)
		writeFile(t, filepath.Join(dir, "signalbox.db"), "")
		s := openStore(t, dir)
		write(t, s, createRows, insertRow("a"))
		wantText(t, s.reader, allRows, "a")
	})

	t.Run("should_keep_committed_rows_when_store_is_closed_and_reopened", func(t *testing.T) {
		dir := newDir(t)
		s := openStore(t, dir)
		write(t, s, createRows, insertRow("a"))
		write(t, s, insertRow("b"))
		closeStore(t, s)
		wantNames(t, dir, "signalbox.db", "signalbox.lock")
		wantText(t, openStore(t, dir).reader, allRows, "a b")
	})
}

func TestOpenPath(t *testing.T) {
	t.Run("should_open_the_intended_file_when_data_directory_path_has_a_question_mark_hash_or_percent", func(t *testing.T) {
		for _, name := range []string{"a?b", "a?mode=memory", "a#b", "a%41b", "a%00b", "a b", `a ?#%41'"+&;b`} {
			t.Run(name, func(t *testing.T) {
				root := homeguard.New(t)
				dir := holdDir(t, filepath.Join(root, name))
				s := openStore(t, dir)
				write(t, s, createRows, insertRow("a"))
				wantText(t, s.reader, allRows, "a")
				closeStore(t, s)

				var files []string
				err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
					if !entry.IsDir() {
						files = append(files, path)
					}
					return err
				})
				want := []string{filepath.Join(dir, "signalbox.db"), filepath.Join(dir, "signalbox.lock")}
				if err != nil || !slices.Equal(files, want) {
					t.Errorf("the files are %q, %v; want %q", files, err, want)
				}
				if info, err := os.Lstat(want[0]); err != nil || info.Mode() != 0o600 {
					t.Errorf("%s: %v, %v; want mode 0600", want[0], info, err)
				}
			})
		}
	})

	t.Run("should_fail_when_the_directory_is_not_an_absolute_path", func(t *testing.T) {
		root := homeguard.New(t)
		t.Chdir(root)
		before := snapshot(t, root)
		for _, dir := range []string{"", "home"} {
			s, err := Open(t.Context(), dir)
			if err == nil {
				closeStore(t, s)
			}
			if err == nil || !strings.Contains(err.Error(), "not an absolute path") {
				t.Errorf("Open(%q): error = %v, want one that says the path is not absolute", dir, err)
			}
		}
		wantUnchanged(t, before, snapshot(t, root))
	})
}

func TestNewDatabase(t *testing.T) {
	t.Run("should_make_no_rollback_journal_when_a_database_is_new", func(t *testing.T) {
		for _, state := range []string{"missing", "empty"} {
			t.Run(state, func(t *testing.T) {
				dir := newDir(t)
				path := filepath.Join(dir, "signalbox.db")
				if state == "empty" {
					writeFile(t, path, "")
				}
				// SQLite cannot make a journal where a directory has its name.
				if err := os.Mkdir(path+"-journal", 0o700); err != nil {
					t.Fatal(err)
				}
				if err := createDatabase(t.Context(), path, os.Geteuid()); err != nil {
					t.Errorf("createDatabase: %v", err)
				}
				if info, err := os.Lstat(path); err != nil || info.Size() == 0 {
					t.Errorf("the database is %v, %v; want one that is not empty", info, err)
				}
				if err := os.Remove(path + "-journal"); err != nil {
					t.Fatal(err)
				}
				openStore(t, dir)
			})
		}
	})

	t.Run("should_create_no_file_when_a_connection_finds_none", func(t *testing.T) {
		// SQLite would make the file with mode 0644.
		dir := newDir(t)
		path := filepath.Join(dir, "signalbox.db")
		for _, dsn := range []string{writerDSN(path), readerDSN(path), checkDSN(path), createDSN(path)} {
			db, err := sql.Open("sqlite", dsn)
			if err != nil {
				t.Fatal(err)
			}
			if err := db.PingContext(t.Context()); err == nil {
				t.Errorf("%s: no error, want one", dsn)
			}
			_ = db.Close()
		}
		wantNames(t, dir, "signalbox.lock")
	})
}

func TestHandles(t *testing.T) {
	t.Run("should_enforce_foreign_keys_and_recursive_triggers_on_every_pooled_connection", func(t *testing.T) {
		s := openStore(t, newDir(t))
		write(t, s, "CREATE TABLE parents (id INTEGER PRIMARY KEY)",
			"CREATE TABLE children (parent INTEGER NOT NULL REFERENCES parents (id))")
		wantPragmas(t, s.writer, "wal", map[string]string{"synchronous": "2", "secure_delete": "1", "query_only": "0"})
		err := s.WriteTx(t.Context(), execAll("INSERT INTO children VALUES (1)"))
		if err == nil || !strings.Contains(err.Error(), "FOREIGN KEY constraint failed") {
			t.Errorf("a child without a parent: error = %v, want a broken foreign key", err)
		}

		if got := s.reader.Stats().MaxOpenConnections; got != 4 {
			t.Fatalf("the reader opens up to %d connections, want 4", got)
		}
		var conns []*sql.Conn
		for range 4 { // all at once, so each is a connection of its own
			conn, err := s.reader.Conn(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			conns = append(conns, conn)
		}
		for i, conn := range conns {
			wantPragmas(t, conn, "wal", map[string]string{"query_only": "1"})
			_, err := conn.ExecContext(t.Context(), "INSERT INTO parents VALUES (1)")
			if err == nil || !strings.Contains(err.Error(), "readonly") {
				t.Errorf("a write on reader %d: error = %v, want a refusal", i, err)
			}
		}
		for _, conn := range conns {
			if err := conn.Close(); err != nil {
				t.Error(err)
			}
		}
		if got := s.reader.Stats().Idle; got != 4 {
			t.Errorf("the reader keeps %d connections, want 4", got)
		}
		if got := s.writer.Stats().MaxOpenConnections; got != 1 {
			t.Errorf("the writer opens up to %d connections, want 1", got)
		}
	})

	t.Run("should_refuse_connection_when_a_pragma_value_holds_two_statements", func(t *testing.T) {
		sqlite.StrictPragmas(false)
		dir := newDir(t)
		openStore(t, dir)
		db := rawDB(t, filepath.Join(dir, "signalbox.db"), "foreign_keys(1);SELECT 1")
		if err := db.PingContext(t.Context()); !errors.Is(err, sqlite.ErrMultiStatementPragma) {
			t.Errorf("error = %v, want %v", err, sqlite.ErrMultiStatementPragma)
		}
	})
}

func wantPragmas(t *testing.T, db querier, journalMode string, more map[string]string) {
	t.Helper()
	wantText(t, db, "PRAGMA journal_mode", journalMode)
	wantText(t, db, "PRAGMA foreign_keys", "1")
	wantText(t, db, "PRAGMA recursive_triggers", "1")
	wantText(t, db, "PRAGMA busy_timeout", "5000")
	for name, want := range more {
		wantText(t, db, "PRAGMA "+name, want)
	}
}

func TestContext(t *testing.T) {
	t.Run("should_return_the_error_of_the_context_when_it_ends_during_the_open", func(t *testing.T) {
		dir := newDir(t)
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		_, err := Open(ctx, dir)
		var noWAL *WALError
		if !errors.Is(err, context.Canceled) || errors.As(err, &noWAL) {
			t.Errorf("error = %v, want %v and nothing about the file system", err, context.Canceled)
		}
		wantNames(t, dir, "signalbox.lock")
	})

	t.Run("should_return_the_error_of_the_context_when_it_ends_during_the_creation", func(t *testing.T) {
		dir := newDir(t)
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if err := createDatabase(ctx, filepath.Join(dir, "signalbox.db"), os.Geteuid()); !errors.Is(err, context.Canceled) {
			t.Errorf("error = %v, want %v", err, context.Canceled)
		}
		openStore(t, dir) // the empty file is no obstacle
	})
}
