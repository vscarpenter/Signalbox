// Package store keeps the data of Signalbox in one SQLite database.
package store

import (
	"context"
	"database/sql"
	"errors"
	"os"

	_ "modernc.org/sqlite"
)

const (
	fileName     = "signalbox.db"
	walCheckName = "wal-check.db"
	readerConns  = 4
)

// ErrNestedWriteTx is what WriteTx returns inside another WriteTx.
var ErrNestedWriteTx = errors.New("stub")

// A Store is a stub.
type Store struct {
	writer, reader *sql.DB
}

type environment struct {
	uid        int
	tryWAL     func(ctx context.Context, dsn string) error
	readPragma func(ctx context.Context, db *sql.DB, name string) (string, error)
}

func systemEnvironment() environment {
	return environment{uid: os.Geteuid(), tryWAL: tryWAL, readPragma: readPragma}
}

// Open is a stub.
func Open(ctx context.Context, dir string) (*Store, error) {
	return systemEnvironment().open(ctx, dir)
}

func (env environment) open(ctx context.Context, dir string) (*Store, error) {
	writer, err := sql.Open("sqlite", writerDSN(dir))
	if err != nil {
		return nil, err
	}
	reader, err := sql.Open("sqlite", readerDSN(dir))
	return &Store{writer: writer, reader: reader}, err
}

// Close is a stub.
func (s *Store) Close() error { return errors.Join(s.reader.Close(), s.writer.Close()) }

// WriteTx is a stub.
func (s *Store) WriteTx(ctx context.Context, fn func(ctx context.Context, tx *sql.Tx) error) error {
	return nil
}

func writerDSN(path string) string { return ":memory:" }

func readerDSN(path string) string { return ":memory:" }
