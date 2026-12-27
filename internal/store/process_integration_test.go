//go:build integration

package store

import (
	"bufio"
	"context"
	"database/sql"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

const (
	// childEnv, when set, tells TestOtherProcess that it is the other process.
	// Its value is what to do and the data directory, with a space between them.
	childEnv = "SIGNALBOX_TEST_STORE_CHILD"

	childLeavesLog = "leave-log" // write rows, and wait to be killed
	childLocks     = "lock"      // try to get the write lock once

	// childLeavesJournal waits to be killed in the middle of a transaction that
	// uses a rollback journal and has written to the database file. A kill while
	// SQLite changes a file to WAL mode leaves the same.
	childLeavesJournal = "leave-journal"

	// childLeavesFirstJournal does so in a new file, where nothing is committed.
	childLeavesFirstJournal = "leave-first-journal"

	// childIsLimited, with a number of bytes after it, opens the store where no
	// file can get longer than that, and prints the error. The limit is for a
	// whole process, and go test writes files too.
	childIsLimited = "limit="

	// insertManyRows adds 300 rows, which take many pages.
	insertManyRows = "INSERT INTO rows WITH RECURSIVE n (i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < 300)" +
		" SELECT i || printf('%0200d', 0) FROM n"

	// leftRows is how many rows the table "rows" has after childLeavesLog, and
	// journalRows how many are committed there after childLeavesJournal.
	leftRows    = "301"
	journalRows = "300"
)

// TestOtherProcess is both the test and what it starts: its own test binary a
// second time, as another process.
func TestOtherProcess(t *testing.T) {
	if task, dir, found := strings.Cut(os.Getenv(childEnv), " "); found {
		runChild(t, task, dir)
		return
	}

	t.Run("should_keep_committed_rows_when_the_process_is_killed", func(t *testing.T) {
		dir := newDir(t)
		leaveLog(t, dir)
		s := openStore(t, dir)
		wantText(t, s.reader, "SELECT count(*) FROM rows", leftRows)
		wantText(t, s.reader, "SELECT count(*) FROM rows WHERE value = 'only in the log'", "1")
	})

	t.Run("should_open_with_the_committed_rows_when_a_killed_process_left_a_rollback_journal", func(t *testing.T) {
		for _, tt := range []struct{ name, task, query, want string }{
			{"database", childLeavesJournal, "SELECT count(*) FROM rows", journalRows},
			{"new_database", childLeavesFirstJournal, "SELECT count(*) FROM sqlite_schema", "0"},
			{"new_database_before_its_first_page", childLeavesFirstJournal, "SELECT count(*) FROM sqlite_schema", "0"},
		} {
			t.Run(tt.name, func(t *testing.T) {
				dir := newDir(t)
				leaveJournal(t, tt.task, dir)
				if tt.name == "new_database_before_its_first_page" {
					if err := os.Truncate(filepath.Join(dir, "signalbox.db"), 0); err != nil {
						t.Fatal(err)
					}
				}
				s := openStore(t, dir)
				wantText(t, s.reader, tt.query, tt.want)
				wantText(t, s.reader, "PRAGMA integrity_check", "ok")
				write(t, s, "CREATE TABLE more (value TEXT)")
				wantNames(t, dir, "signalbox.db", "signalbox.db-shm", "signalbox.db-wal", "signalbox.lock")
			})
		}
	})

	t.Run("should_keep_the_lock_of_a_writer_when_the_store_is_opened_again_in_the_process", func(t *testing.T) {
		// The kernel drops the locks of a process on a file when the process
		// closes any descriptor of it.
		dir := newDir(t)
		first := openStore(t, dir)
		write(t, first, createRows)
		err := first.WriteTx(t.Context(), func(ctx context.Context, tx *sql.Tx) error {
			if err := execAll(insertRow("a"))(ctx, tx); err != nil {
				return err
			}
			second := openStore(t, dir)
			wantText(t, second.reader, "SELECT count(*) FROM rows", "0")
			closeStore(t, second)
			if got := startChild(t, childLocks, dir); !strings.Contains(got, "database is locked") {
				t.Errorf("another process that wants to write says %q, want that the database is locked", got)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		if got := startChild(t, childLocks, dir); got != "<nil>" {
			t.Errorf("after the transaction another process says %q, want <nil>", got)
		}
		wantText(t, first.reader, allRows, "a")
	})
}

// runChild does what the parent asks for, prints one line and waits.
func runChild(t *testing.T, task, dir string) {
	line := ""
	switch task {
	case childLeavesLog:
		path := filepath.Join(dir, "signalbox.db")
		writeFile(t, path, "") // SQLite gives the side files the same mode
		db := rawDB(t, path, "journal_mode(WAL)")
		for _, statement := range []string{
			createRows,
			insertManyRows,
			"PRAGMA wal_checkpoint(TRUNCATE)", // they go into the database file
			insertRow("only in the log"),
		} {
			if _, err := db.Exec(statement); err != nil {
				t.Fatal(err)
			}
		}
	case childLeavesJournal, childLeavesFirstJournal:
		path := filepath.Join(dir, "signalbox.db")
		writeFile(t, path, "")
		db := rawDB(t, path, "journal_mode(DELETE)", "cache_size(1)")
		statements := []string{createRows, insertManyRows, "BEGIN", insertManyRows}
		if task == childLeavesFirstJournal {
			statements = []string{"BEGIN", createRows, insertManyRows}
		}
		for _, statement := range statements {
			if _, err := db.Exec(statement); err != nil {
				t.Fatal(err)
			}
		}
	case childLocks:
		_, err := rawDB(t, filepath.Join(dir, "signalbox.db"), "busy_timeout(0)").Exec("BEGIN IMMEDIATE")
		line = fmt.Sprint(err)
	default:
		limit, err := strconv.ParseUint(strings.TrimPrefix(task, childIsLimited), 10, 64)
		if err != nil {
			t.Fatal(err)
		}
		signal.Ignore(syscall.SIGXFSZ) // it would end the process
		if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &syscall.Rlimit{Cur: limit, Max: limit}); err != nil {
			t.Fatal(err)
		}
		line = fmt.Sprint(openWith(t, systemEnvironment(), dir))
	}
	fmt.Println(line)
	_, _ = io.Copy(io.Discard, os.Stdin) // ends when the parent does
}

// startChild runs another process until it has done its task, kills it and
// returns the line that it printed.
func startChild(t *testing.T, task, dir string) string {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	// The child gets no other flag, so it does not write the log of go test.
	cmd := exec.Command(exe, "-test.run=^TestOtherProcess$")
	cmd.Env = append(os.Environ(), childEnv+"="+task+" "+dir)
	cmd.Stderr = os.Stderr
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	defer stdin.Close()
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	line, err := bufio.NewReader(stdout).ReadString('\n')
	_ = cmd.Process.Kill()
	_ = cmd.Wait() // it was killed, so it always reports an error
	if err != nil {
		t.Fatalf("the child printed %q: %v", line, err)
	}
	return strings.TrimSuffix(line, "\n")
}

// leaveLog makes the files that a killed daemon leaves: a database with leftRows
// rows, one of them only in signalbox.db-wal.
func leaveLog(t *testing.T, dir string) {
	t.Helper()
	if got := startChild(t, childLeavesLog, dir); got != "" {
		t.Fatalf("the child printed %q", got)
	}
	wantContent(t, filepath.Join(dir, "signalbox.db-wal"))
}

// leaveJournal makes the files that a process leaves when it is killed while it
// has a rollback journal. task is childLeavesJournal or childLeavesFirstJournal.
func leaveJournal(t *testing.T, task, dir string) {
	t.Helper()
	if got := startChild(t, task, dir); got != "" {
		t.Fatalf("the child printed %q", got)
	}
	wantContent(t, filepath.Join(dir, "signalbox.db"))
	wantContent(t, filepath.Join(dir, "signalbox.db-journal"))
}

func wantContent(t *testing.T, path string) {
	t.Helper()
	if info, err := os.Lstat(path); err != nil || info.Size() == 0 {
		t.Fatalf("the child left no content in %s: %v, %v", path, info, err)
	}
}
