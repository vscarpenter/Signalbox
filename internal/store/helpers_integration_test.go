//go:build integration

package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/vscarpenter/Signalbox/internal/clock"
	"github.com/vscarpenter/Signalbox/internal/datadir"
	"github.com/vscarpenter/Signalbox/internal/testutil/homeguard"
)

// newDir returns a new data directory, which the test holds until it ends.
func newDir(t *testing.T) string {
	t.Helper()
	return holdDir(t, filepath.Join(homeguard.New(t), "signalbox"))
}

func holdDir(t *testing.T, path string) string {
	t.Helper()
	dir, err := datadir.Open(path, clock.NewManual(time.Unix(0, 0)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = dir.Close() })
	return dir.Path()
}

// openStore opens the store in dir and closes it at the end of the test.
func openStore(t *testing.T, dir string) *Store {
	t.Helper()
	s, err := Open(t.Context(), dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func closeStore(t *testing.T, s *Store) {
	t.Helper()
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
}

// environmentWith returns what Open uses, with one change.
func environmentWith(change func(*environment)) environment {
	env := systemEnvironment()
	change(&env)
	return env
}

// rawDB opens a database with the driver alone, without the code of this package.
func rawDB(t *testing.T, path string, pragmas ...string) *sql.DB {
	t.Helper()
	name := url.URL{Scheme: "file", Path: path, RawQuery: url.Values{"_pragma": pragmas}.Encode()}
	db, err := sql.Open("sqlite", name.String())
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	return db
}

// pageSize is that of the databases in the tests.
const pageSize = 4096

const createRows = "CREATE TABLE rows (value TEXT NOT NULL)"

func insertRow(value string) string { return "INSERT INTO rows VALUES ('" + value + "')" }

// write runs the statements in one WriteTx. If an earlier transaction has kept
// the writer, it fails at the deadline.
func write(t *testing.T, s *Store, statements ...string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	if err := s.WriteTx(ctx, execAll(statements...)); err != nil {
		t.Fatalf("WriteTx: %v", err)
	}
}

func execAll(statements ...string) func(context.Context, *sql.Tx) error {
	return func(ctx context.Context, tx *sql.Tx) error {
		for _, statement := range statements {
			if _, err := tx.ExecContext(ctx, statement); err != nil {
				return fmt.Errorf("%s: %w", statement, err)
			}
		}
		return nil
	}
}

type querier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// queryText returns the one value that a query gives.
func queryText(t *testing.T, db querier, query string) string {
	t.Helper()
	var value string
	if err := db.QueryRowContext(t.Context(), query).Scan(&value); err != nil {
		t.Errorf("%s: %v", query, err)
	}
	return value
}

func wantText(t *testing.T, db querier, query, want string) {
	t.Helper()
	if got := queryText(t, db, query); got != want {
		t.Errorf("%s = %q, want %q", query, got, want)
	}
}

const allRows = "SELECT coalesce(group_concat(value, ' '), '') FROM (SELECT value FROM rows ORDER BY rowid)"

// setUmask changes the umask of the process until the test ends. Such a test
// cannot run beside others. homeguard.New makes sure of that.
func setUmask(t *testing.T, mask int) {
	t.Helper()
	before := syscall.Umask(mask)
	t.Cleanup(func() { syscall.Umask(before) })
}

// describe returns type, mode, time and content of path, without following a
// link. It leaves out the time of a directory, which changes with wal-check.db.
//
// It opens the file. So call it for a database only while this process has the
// database not open: closing any descriptor of a file drops SQLite's locks.
func describe(t *testing.T, path string) string {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil {
		return "missing"
	}
	switch info.Mode().Type() {
	case 0:
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return fmt.Sprintf("%v %v %d bytes %x", info.Mode(), info.ModTime(), len(content), sha256.Sum256(content))
	case fs.ModeSymlink:
		target, _ := os.Readlink(path)
		return "link to " + target
	}
	return info.Mode().String()
}

// snapshot describes everything below root, one line for each path.
func snapshot(t *testing.T, root string) string {
	t.Helper()
	var all strings.Builder
	err := filepath.WalkDir(root, func(path string, _ fs.DirEntry, err error) error {
		fmt.Fprintf(&all, "%s: %s\n", path, describe(t, path))
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return all.String()
}

func wantUnchanged(t *testing.T, before, after string) {
	t.Helper()
	if after != before {
		t.Errorf("the disk has changed.\nbefore:\n%safter:\n%s", before, after)
	}
}

// wantNames checks which files a directory has. want is in the order of the
// alphabet.
func wantNames(t *testing.T, dir string, want ...string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, entry := range entries {
		got = append(got, entry.Name())
	}
	if !slices.Equal(got, want) {
		t.Errorf("%s has the files %q, want %q", dir, got, want)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}
