package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"syscall"

	"github.com/vscarpenter/Signalbox/internal/private"
)

const (
	walCheckName = "wal-check.db"
	walMode      = "wal"
)

// A WALError says that SQLite cannot keep a write-ahead log in Dir. Err is what
// went wrong in the test.
type WALError struct {
	Dir string
	Err error
}

func (e *WALError) Error() string {
	return fmt.Sprintf("the file system of %s does not support SQLite WAL mode (%v); choose a directory on a local disk %s",
		e.Dir, e.Err, private.Elsewhere)
}

func (e *WALError) Unwrap() error { return e.Err }

// A PragmaError says that a connection to the database at Path does not have a
// setting that keeps the data right.
type PragmaError struct {
	Path, Pragma string
	Got, Want    string
}

func (e *PragmaError) Error() string {
	return fmt.Sprintf("%s cannot be opened safely: pragma %s is %s, but it must be %s; no row was changed",
		e.Path, e.Pragma, e.Got, e.Want)
}

// testWAL finds out whether SQLite can keep a write-ahead log in dir. It uses a
// file of its own, so that a database is not opened at all where that fails.
func (env environment) testWAL(ctx context.Context, dir string) error {
	path := filepath.Join(dir, walCheckName)
	if err := removeWALCheck(path); err != nil { // a crash can have left it
		return err
	}
	err := private.CreateFile(path, env.uid)
	if err == nil {
		err = env.tryWAL(ctx, writerDSN(path))
		if ctx.Err() != nil {
			err = ctx.Err()
		} else if err != nil {
			err = &WALError{Dir: dir, Err: err}
		}
	}
	return errors.Join(err, removeWALCheck(path))
}

func removeWALCheck(path string) error {
	var failed []error
	for _, suffix := range []string{"", "-journal", "-wal", "-shm"} {
		// Unlike os.Remove, unlink never removes a directory.
		if err := syscall.Unlink(path + suffix); err != nil && !errors.Is(err, fs.ErrNotExist) {
			failed = append(failed, &fs.PathError{Op: "remove", Path: path + suffix, Err: err})
		}
	}
	return errors.Join(failed...)
}

// tryWAL writes a row to the database that dsn names, and moves it from the log
// into the file.
func tryWAL(ctx context.Context, dsn string) (err error) {
	db := openDB(dsn, 1)
	defer func() { err = errors.Join(err, db.Close()) }()

	mode, err := readPragma(ctx, db, "journal_mode")
	if err != nil {
		return err
	}
	if mode != walMode {
		return fmt.Errorf("journal_mode is %s, but it must be %s", mode, walMode)
	}
	if _, err := db.ExecContext(ctx, "CREATE TABLE scratch (value INTEGER); INSERT INTO scratch VALUES (1)"); err != nil {
		return err
	}
	var busy, logged, copied int
	if err := db.QueryRowContext(ctx, "PRAGMA wal_checkpoint").Scan(&busy, &logged, &copied); err != nil {
		return err
	}
	return checkpointError(busy, logged, copied)
}

// checkpointError reads the answer of PRAGMA wal_checkpoint after a write.
func checkpointError(busy, logged, copied int) error {
	if busy != 0 || logged < 1 || copied != logged {
		return fmt.Errorf("a checkpoint answers busy %d and copies %d of %d pages", busy, copied, logged)
	}
	return nil
}

// checkPrivate refuses a file of the database, backups/ or shadow/ if others can
// use it. What does not exist is in order.
func checkPrivate(dir string, uid int) error {
	for _, object := range []struct {
		name  string
		check func(path string, info fs.FileInfo, uid int) error
	}{
		{fileName, private.CheckFile},
		{fileName + "-wal", private.CheckFile},
		{fileName + "-shm", private.CheckFile},
		{"backups", private.CheckDir},
		{"shadow", private.CheckDir},
	} {
		path := filepath.Join(dir, object.name)
		info, err := os.Lstat(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err == nil {
			err = object.check(path, info, uid)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// createDatabase makes the database file if it is missing, and puts an empty one
// in WAL mode. A start that was killed right after it made the file leaves it
// empty.
//
// The connection for this keeps no rollback journal. With one, a kill in the
// middle would leave the journal, and no read-only connection could open the
// database again. Without one it leaves the file empty or finished.
func createDatabase(ctx context.Context, path string, uid int) error {
	info, err := os.Lstat(path)
	if err == nil && info.Size() > 0 {
		return nil
	}
	if errors.Is(err, fs.ErrNotExist) {
		err = private.CreateFile(path, uid)
	}
	if err != nil {
		return err
	}
	db := openDB(dsn(path, url.Values{
		"mode":    {"rw"},
		"_pragma": {busyTimeout, "journal_mode(OFF)", "journal_mode(WAL)"},
	}), 1)
	if err := errors.Join(db.PingContext(ctx), db.Close()); err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	return nil
}

// checkPragmas reads back, on both handles, the pragmas that rows depend on. A
// data source name with a mistake in it can work without an error.
func (env environment) checkPragmas(ctx context.Context, path string, s *Store) error {
	for _, db := range []*sql.DB{s.writer, s.reader} {
		for _, pragma := range []struct{ name, want string }{
			{"journal_mode", walMode}, {"foreign_keys", "1"}, {"recursive_triggers", "1"},
		} {
			got, err := env.readPragma(ctx, db, pragma.name)
			if err != nil {
				return fmt.Errorf("open %s: %w", path, err)
			}
			if got != pragma.want {
				return &PragmaError{Path: path, Pragma: pragma.name, Got: got, Want: pragma.want}
			}
		}
	}
	return nil
}

func readPragma(ctx context.Context, db *sql.DB, name string) (string, error) {
	var value string
	err := db.QueryRowContext(ctx, "PRAGMA "+name).Scan(&value)
	return value, err
}
