// Package store keeps the data of Signalbox in one SQLite database.
//
// The daemon opens it after datadir.Open has given it the directory, and closes
// it before it gives the directory up:
//
//	db, err := store.Open(ctx, dir.Path())
//	// ...
//	defer db.Close()
//
// While a Store is open, no code of the daemon opens signalbox.db or its -wal
// and -shm files itself, not even to read them. When a process closes any
// descriptor of a file, the kernel drops the locks that SQLite has on that file
// in this process. os.Lstat is safe.
//
// Section 3 of tasks/store-schema-v1/spec.md has the settings, the order of the
// checks and the messages.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	"modernc.org/sqlite"
)

const (
	fileName = "signalbox.db"

	readerConns = 4
)

// A Store is the open database. It has one connection that writes and up to four
// that read. Its methods are safe for use by several goroutines.
type Store struct {
	writer *sql.DB
	reader *sql.DB
}

// Open checks dir and the database in it, creates the database if it is missing,
// and opens it. dir is an absolute path that the caller holds with datadir.Open.
// The end of ctx ends the checks, and does nothing to a Store that is open.
//
// When a check fails, errors.As finds the cause: a *private.RefusedError for a
// file or a directory that others can use, a *WALError for a file system that
// SQLite cannot work on, a *DamagedError for a database with broken content, and
// a *PragmaError for a setting that did not hold. No row has changed then.
func Open(ctx context.Context, dir string) (*Store, error) {
	return systemEnvironment().open(ctx, dir)
}

// environment is what Open uses and a test replaces to make a check fail.
type environment struct {
	uid        int
	tryWAL     func(ctx context.Context, dsn string) error
	readPragma func(ctx context.Context, db *sql.DB, name string) (string, error)
}

func systemEnvironment() environment {
	return environment{uid: os.Geteuid(), tryWAL: tryWAL, readPragma: readPragma}
}

func (env environment) open(ctx context.Context, dir string) (*Store, error) {
	if !filepath.IsAbs(dir) {
		return nil, fmt.Errorf("the data directory %q is not an absolute path", dir)
	}
	sqlite.StrictPragmas(true) // for every connection of this process from now on

	path := filepath.Join(dir, fileName)
	if err := env.testWAL(ctx, dir); err != nil {
		return nil, err
	}
	if err := checkPrivate(dir, env.uid); err != nil {
		return nil, err
	}
	if err := checkContent(ctx, path); err != nil {
		return nil, err
	}
	if err := createDatabase(ctx, path, env.uid); err != nil {
		return nil, err
	}

	s := &Store{writer: openDB(writerDSN(path), 1), reader: openDB(readerDSN(path), readerConns)}
	err := env.checkPragmas(ctx, path, s)
	if err == nil {
		err = checkPrivate(dir, env.uid) // SQLite has made the side files by now
	}
	if err != nil {
		return nil, errors.Join(err, s.Close())
	}
	return s, nil
}

// Close closes the readers and then the writer. It does not wait. A read that is
// still open goes on to its end, and so does a write, so end them first: after
// Close the caller lets another daemon have the directory.
func (s *Store) Close() error {
	return errors.Join(s.reader.Close(), s.writer.Close())
}

// ErrNestedWriteTx is the error of a WriteTx inside another one.
var ErrNestedWriteTx = errors.New("a write transaction cannot start inside another one")

// insideWriteTx is the key of a mark in the context that WriteTx gives to fn.
type insideWriteTx struct{ store *Store }

// WriteTx runs fn in one transaction, which is the only one that writes from its
// start to its end. A second call waits until the first has ended or its own ctx
// ends. WriteTx commits when fn returns nil. It rolls back and returns the error
// when fn returns one, and rolls back too when fn panics or ctx ends.
//
// Every other write waits for fn, so fn starts no subprocess and makes no
// network call. It uses the context that it gets: a WriteTx with that context
// fails with ErrNestedWriteTx, and one with another context waits for its own
// caller until that context ends. fn returns each error of tx, and leaves Commit
// and Rollback to WriteTx.
func (s *Store) WriteTx(ctx context.Context, fn func(ctx context.Context, tx *sql.Tx) error) error {
	if ctx.Value(insideWriteTx{s}) != nil {
		return ErrNestedWriteTx
	}
	tx, err := s.writer.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin a write transaction: %w", err)
	}
	// After a commit this does nothing. Its error says nothing new: SQLite has
	// then ended the transaction itself.
	defer func() { _ = tx.Rollback() }()

	if err := fn(context.WithValue(ctx, insideWriteTx{s}, true), tx); err != nil {
		return err
	}
	err = tx.Commit()
	if errors.Is(err, sql.ErrTxDone) && ctx.Err() != nil {
		err = ctx.Err() // database/sql rolled back when the context ended
	}
	if err != nil {
		return fmt.Errorf("commit a write transaction: %w", err)
	}
	return nil
}

// Pragmas that every connection needs, because SQLite does not keep them in the
// file. Another program, such as sqlite3, can hold a lock for a while.
const (
	busyTimeout       = "busy_timeout(5000)"
	foreignKeys       = "foreign_keys(1)"
	recursiveTriggers = "recursive_triggers(1)"
)

// writerDSN names the database for the writer. With synchronous FULL a commit is
// on the disk when it returns. secure_delete overwrites what is deleted.
func writerDSN(path string) string {
	return dsn(path, url.Values{
		"mode":    {"rw"},
		"_txlock": {"immediate"},
		"_pragma": {busyTimeout, "journal_mode(WAL)", "synchronous(FULL)", foreignKeys, recursiveTriggers, "secure_delete(1)"},
	})
}

// readerDSN names the database for the readers.
func readerDSN(path string) string {
	return dsn(path, url.Values{
		"mode":    {"rw"},
		"_pragma": {busyTimeout, foreignKeys, recursiveTriggers, "query_only(1)"},
	})
}

// checkDSN names the database for the check of its content.
func checkDSN(path string) string {
	return dsn(path, url.Values{"mode": {"ro"}, "_pragma": {busyTimeout}})
}

// createDSN names an empty database for the connection that puts it in WAL mode.
// It keeps no rollback journal. With one, a kill in the middle would leave the
// journal, and no read-only connection could open the database again. Without
// one it leaves the file empty or finished.
func createDSN(path string) string {
	return dsn(path, url.Values{
		"mode":    {"rw"},
		"_pragma": {busyTimeout, "journal_mode(OFF)", "journal_mode(WAL)"},
	})
}

// dsn returns the name that the driver opens: a URI with path in it, whatever
// characters path has. Each caller sets a mode without "c", because SQLite would
// create a missing file with mode 0644.
func dsn(path string, parameters url.Values) string {
	name := url.URL{Scheme: "file", Path: path, RawQuery: parameters.Encode()}
	return name.String()
}

// openDB returns a handle with at most conns connections, which it keeps. It
// connects when it is first used.
func openDB(dsn string, conns int) *sql.DB {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		panic(err) // there is no driver of that name, although this package imports it
	}
	db.SetMaxOpenConns(conns)
	db.SetMaxIdleConns(conns)
	return db
}
