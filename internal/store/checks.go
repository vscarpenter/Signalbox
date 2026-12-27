package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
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
// the test showed.
type WALError struct {
	Dir string
	Err error
}

func (e *WALError) Error() string {
	return fmt.Sprintf("the file system of %s does not support SQLite WAL mode (%v); "+
		"move the directory to a local disk, or choose a new one there, %s", e.Dir, e.Err, private.Elsewhere)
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
		} else if showsNoWAL(err) {
			err = &WALError{Dir: dir, Err: err}
		} else if err != nil {
			// This names no other directory: an empty store there would have no holds.
			err = fmt.Errorf("cannot write to %s: %w", dir, err)
		}
	}
	return errors.Join(err, removeWALCheck(path))
}

// A wrongAnswer is what SQLite answers to tryWAL where WAL does not work.
type wrongAnswer string

func (e wrongAnswer) Error() string { return string(e) }

// showsNoWAL reports whether err, from tryWAL, is about the file system: a wrong
// answer, or shared memory that cannot be mapped (https://www.sqlite.org/rescode.html).
// A full disk is not, although it can stop that memory from growing.
func showsNoWAL(err error) bool {
	var failed interface{ Code() int } // a *sqlite.Error, which a test cannot make
	return errors.As(err, new(wrongAnswer)) || errors.As(err, &failed) && failed.Code() == 5386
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
		return wrongAnswer(fmt.Sprintf("journal_mode is %s, but it must be %s", mode, walMode))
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
		return wrongAnswer(fmt.Sprintf("a checkpoint answers busy %d and copies %d of %d pages", busy, copied, logged))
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
		{fileName + "-journal", private.CheckFile},
		{"backups", private.CheckDir},
		{"shadow", private.CheckDir},
	} {
		path := filepath.Join(dir, object.name)
		info, err := os.Lstat(path)
		if err == nil {
			err = object.check(path, info, uid)
		}
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	return nil
}

// errLogAlone says what a person does with a log that has lost its database.
var errLogAlone = errors.New("it is missing or empty, but signalbox.db-wal has content: " +
	"put signalbox.db back, or move that log away before a backup takes its place")

// checkLog refuses a log with content beside a database that is missing or
// empty. SQLite deletes such a log, even on a connection that only reads, and
// the last commits can be in it. It takes a file of 1 byte for empty too.
func checkLog(path string) error {
	database, err := fileSize(path)
	if err != nil || database > 1 {
		return err
	}
	log, err := fileSize(path + "-wal")
	if log > 0 {
		return errLogAlone
	}
	return err
}

// fileSize returns 0 for a file that does not exist.
func fileSize(path string) (int64, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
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
